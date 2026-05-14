package p2p

import (
	"context"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"gpxtofsoc/internal/client/logger"
	"gpxtofsoc/pkg/conf"
	"gpxtofsoc/pkg/transport"
)

// P2P P2P模块接口
type P2P interface {
	Start() error
	Stop() error
	TryP2PConnect(targetClientID string) (transport.Conn, error)
	GetConnectionStatus(targetClientID string) ConnectionStatus
	ListConnections() []ConnectionInfo
}

// ConnectionStatus P2P连接状态
type ConnectionStatus string

const (
	ConnectionStatusDisconnected ConnectionStatus = "disconnected"
	ConnectionStatusConnecting   ConnectionStatus = "connecting"
	ConnectionStatusConnected    ConnectionStatus = "connected"
	ConnectionStatusFailed       ConnectionStatus = "failed"
)

// ConnectionInfo P2P连接信息
type ConnectionInfo struct {
	ClientID   string
	Status     ConnectionStatus
	LocalAddr  string
	RemoteAddr string
	LastActive time.Time
}

// P2PManager P2P管理器
type P2PManager struct {
	config      *conf.ClientConfig
	logger      logger.Logger
	controller  Controller
	ctx         context.Context
	cancel      context.CancelFunc
	connections map[string]*P2PConnection
	mu          sync.RWMutex
}

// Controller 控制模块接口
type Controller interface {
	GetConnection() (io.ReadWriteCloser, error)
	RegisterP2PInfo(info P2PInfo) error
	GetP2PInfo(targetClientID string) (P2PInfo, error)
	WaitForReady(timeout time.Duration) error
}

// P2PInfo P2P信息
type P2PInfo struct {
	ClientID    string   `json:"client_id"`
	LocalAddrs  []string `json:"local_addrs"`
	PublicAddrs []string `json:"public_addrs"`
	RelayAddr   string   `json:"relay_addr"`
}

// NewP2PManager 创建P2P管理器
func NewP2PManager(config *conf.ClientConfig, logger logger.Logger, controller Controller) *P2PManager {
	ctx, cancel := context.WithCancel(context.Background())
	return &P2PManager{
		config:      config,
		logger:      logger,
		controller:  controller,
		ctx:         ctx,
		cancel:      cancel,
		connections: make(map[string]*P2PConnection),
	}
}

// Start 启动P2P模块
func (pm *P2PManager) Start() error {
	// pm.logger.Info("Starting P2P module", nil)

	// 启动连接管理
	go pm.manageConnections()

	return nil
}

// Stop 停止P2P模块
func (pm *P2PManager) Stop() error {
	// pm.logger.Info("Stopping P2P module", nil)
	pm.cancel()

	// 关闭所有P2P连接
	pm.mu.Lock()
	for clientID, conn := range pm.connections {
		if err := conn.Close(); err != nil {
			pm.logger.Error("Failed to close P2P connection", err, map[string]interface{}{
				"client_id": clientID,
			})
		}
	}
	pm.connections = make(map[string]*P2PConnection)
	pm.mu.Unlock()

	return nil
}

// TryP2PConnect 尝试P2P连接
func (pm *P2PManager) TryP2PConnect(targetClientID string) (transport.Conn, error) {
	pm.logger.Debug("Trying P2P connection", map[string]interface{}{
		"target_client_id": targetClientID,
	})

	// 检查是否已有连接
	pm.mu.RLock()
	if conn, ok := pm.connections[targetClientID]; ok {
		if conn.Status == ConnectionStatusConnected {
			pm.mu.RUnlock()
			pm.logger.Debug("Using existing P2P connection", map[string]interface{}{
				"target_client_id": targetClientID,
			})
			return conn, nil
		}
	}
	pm.mu.RUnlock()

	// 获取目标客户端的P2P信息
	p2pInfo, err := pm.controller.GetP2PInfo(targetClientID)
	if err != nil {
		return nil, fmt.Errorf("failed to get P2P info: %v", err)
	}

	// 尝试NAT穿透
	conn, err := pm.AttemptNATTraversal(targetClientID, p2pInfo)
	if err != nil {
		pm.logger.Error("NAT traversal failed", err, map[string]interface{}{
			"target_client_id": targetClientID,
		})
		return nil, fmt.Errorf("NAT traversal failed: %v", err)
	}

	// 记录连接
	pm.mu.Lock()
	pm.connections[targetClientID] = conn
	pm.mu.Unlock()

	pm.logger.Debug("P2P connection established", map[string]interface{}{
		"target_client_id": targetClientID,
		"local_addr":       conn.LocalAddr(),
		"remote_addr":      conn.RemoteAddr(),
	})

	return conn, nil
}

// GetConnectionStatus 获取连接状态
func (pm *P2PManager) GetConnectionStatus(targetClientID string) ConnectionStatus {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	if conn, ok := pm.connections[targetClientID]; ok {
		return conn.Status
	}

	return ConnectionStatusDisconnected
}

// ListConnections 列出所有连接
func (pm *P2PManager) ListConnections() []ConnectionInfo {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	connections := make([]ConnectionInfo, 0, len(pm.connections))
	for clientID, conn := range pm.connections {
		connections = append(connections, ConnectionInfo{
			ClientID:   clientID,
			Status:     conn.Status,
			LocalAddr:  conn.LocalAddr().String(),
			RemoteAddr: conn.RemoteAddr().String(),
			LastActive: conn.LastActive,
		})
	}

	return connections
}

// registerP2PInfo 注册P2P信息到服务端
func (pm *P2PManager) registerP2PInfo() error {
	// 获取本地地址
	localAddrs, err := pm.getLocalAddresses()
	if err != nil {
		return fmt.Errorf("failed to get local addresses: %v", err)
	}

	// 创建P2P信息
	p2pInfo := P2PInfo{
		ClientID:    pm.config.ClientID,
		LocalAddrs:  localAddrs,
		PublicAddrs: []string{}, // 后续通过STUN获取
		RelayAddr:   pm.config.ServerDataAddr,
	}

	// 注册到服务端
	return pm.controller.RegisterP2PInfo(p2pInfo)
}

// getLocalAddresses 获取本地地址
func (pm *P2PManager) getLocalAddresses() ([]string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil, err
	}

	localAddrs := make([]string, 0)
	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
			if ipNet.IP.To4() != nil {
				localAddrs = append(localAddrs, ipNet.IP.String())
			}
		}
	}

	return localAddrs, nil
}

// manageConnections 管理P2P连接
func (pm *P2PManager) manageConnections() {
	// 首先等待连接就绪
	if err := pm.controller.WaitForReady(60 * time.Second); err != nil {
		pm.logger.Error("Failed to wait for connection ready", err, nil)
		// 继续运行，后续会重试
	}

	// 首次注册P2P信息
	if err := pm.registerP2PInfo(); err != nil {
		pm.logger.Error("Failed to register P2P info", err, nil)
	}

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-pm.ctx.Done():
			return
		case <-ticker.C:
			pm.cleanupConnections()
			pm.refreshP2PInfo()
		}
	}
}

// cleanupConnections 清理过期连接
func (pm *P2PManager) cleanupConnections() {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	now := time.Now()
	for clientID, conn := range pm.connections {
		if now.Sub(conn.LastActive) > 5*time.Minute {
			pm.logger.Info("Cleaning up inactive P2P connection", map[string]interface{}{
				"client_id": clientID,
			})
			conn.Close()
			delete(pm.connections, clientID)
		}
	}
}

// refreshP2PInfo 刷新P2P信息
func (pm *P2PManager) refreshP2PInfo() {
	if err := pm.registerP2PInfo(); err != nil {
		pm.logger.Error("Failed to refresh P2P info", err, nil)
	}
}
