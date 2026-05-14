package data

import (
	"context"
	"fmt"
	"net"
	"os"
	"sync"
	"time"

	"gpxtofsoc/internal/server/logger"
	"gpxtofsoc/pkg/conf"

	"github.com/hashicorp/yamux"
)

// DataModule 数据模块接口
type DataModule interface {
	Start() error
	Stop() error
	RegisterClient(clientID string, conn net.Conn)
	UnregisterClient(clientID string)
	GetClientConn(clientID string) net.Conn
	GetYamuxSession(clientID string) *yamux.Session
	HandleExternalConnection(conn net.Conn, clientID string, proxyName string)
	SetStreamHandler(handler func(clientID string, stream net.Conn))
}

// ConnectionPool 连接池
type ConnectionPool struct {
	conns   map[string]net.Conn
	mutex   sync.RWMutex
	timeout time.Duration
}

// NewConnectionPool 创建连接池
func NewConnectionPool(timeout time.Duration) *ConnectionPool {
	return &ConnectionPool{
		conns:   make(map[string]net.Conn),
		timeout: timeout,
	}
}

// Add 添加连接
func (p *ConnectionPool) Add(key string, conn net.Conn) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.conns[key] = conn
}

// Get 获取连接
func (p *ConnectionPool) Get(key string) net.Conn {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return p.conns[key]
}

// Remove 移除连接
func (p *ConnectionPool) Remove(key string) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if conn, ok := p.conns[key]; ok {
		conn.Close()
		delete(p.conns, key)
	}
}

// List 列出所有连接
func (p *ConnectionPool) List() []string {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	keys := make([]string, 0, len(p.conns))
	for key := range p.conns {
		keys = append(keys, key)
	}
	return keys
}

// dataModule 数据模块实现
type dataModule struct {
	config        *conf.ServerConfig
	listener      net.Listener
	clientPool    *ConnectionPool
	yamuxSessions map[string]*yamux.Session
	externalPool  *ConnectionPool
	logger        logger.Logger
	ctx           context.Context
	cancel        context.CancelFunc
	streamHandler func(clientID string, stream net.Conn)
}

// NewDataModule 创建数据模块实例
func NewDataModule(config *conf.ServerConfig, logger logger.Logger) DataModule {
	ctx, cancel := context.WithCancel(context.Background())
	return &dataModule{
		config:        config,
		clientPool:    NewConnectionPool(time.Duration(config.Yamux.StreamCloseTimeout)),
		yamuxSessions: make(map[string]*yamux.Session),
		externalPool:  NewConnectionPool(60 * time.Second),
		logger:        logger,
		ctx:           ctx,
		cancel:        cancel,
	}
}

// Start 启动数据模块
func (d *dataModule) Start() error {
	var err error
	d.listener, err = net.Listen("tcp", d.config.DataBindAddr)
	if err != nil {
		return fmt.Errorf("failed to start data listener: %w", err)
	}

	go d.acceptClientConnections()
	go d.cleanupConnections()

	return nil
}

// Stop 停止数据模块
func (d *dataModule) Stop() error {
	d.cancel()
	if d.listener != nil {
		d.listener.Close()
	}

	// 关闭所有客户端连接
	for _, clientID := range d.clientPool.List() {
		d.clientPool.Remove(clientID)
	}

	// 关闭所有外部连接
	for _, key := range d.externalPool.List() {
		d.externalPool.Remove(key)
	}

	return nil
}

// RegisterClient 注册客户端连接
func (d *dataModule) RegisterClient(clientID string, conn net.Conn) {
	d.clientPool.Add(clientID, conn)
}

// UnregisterClient 注销客户端连接
func (d *dataModule) UnregisterClient(clientID string) {
	d.clientPool.Remove(clientID)
}

// GetClientConn 获取客户端连接
func (d *dataModule) GetClientConn(clientID string) net.Conn {
	return d.clientPool.Get(clientID)
}

// GetYamuxSession 获取客户端的yamux会话
func (d *dataModule) GetYamuxSession(clientID string) *yamux.Session {
	session, ok := d.yamuxSessions[clientID]
	if !ok {
		return nil
	}
	return session
}

// SetStreamHandler 设置流处理器
func (d *dataModule) SetStreamHandler(handler func(clientID string, stream net.Conn)) {
	d.streamHandler = handler
}

// HandleExternalConnection 处理外部连接
func (d *dataModule) HandleExternalConnection(conn net.Conn, clientID string, proxyName string) {
	defer conn.Close()

	// 获取客户端连接
	clientConn := d.clientPool.Get(clientID)
	if clientConn == nil {
		d.logger.Error("client not found", nil, map[string]interface{}{
			"clientID": clientID,
		})
		return
	}

	// 转发数据
	d.forwardData(conn, clientConn, proxyName)
}

// acceptClientConnections 接受客户端数据连接
func (d *dataModule) acceptClientConnections() {
	for {
		conn, err := d.listener.Accept()
		if err != nil {
			select {
			case <-d.ctx.Done():
				return
			default:
				d.logger.Warn("failed to accept connection", map[string]interface{}{
					"error": err.Error(),
				})
				continue
			}
		}

		// 处理客户端连接
		go d.handleClientConnection(conn)
	}
}

// handleClientConnection 处理客户端连接
func (d *dataModule) handleClientConnection(conn net.Conn) {
	defer conn.Close()

	// 读取客户端ID
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		d.logger.Error("failed to read client ID", err, nil)
		return
	}

	// 解析客户端ID
	clientID := string(buf[:n])
	d.logger.Debug("Client connected to data channel", map[string]interface{}{
		"clientID": clientID,
	})

	// 配置Yamux
	yamuxConfig := &yamux.Config{
		KeepAliveInterval:      time.Duration(d.config.Yamux.KeepaliveInterval),
		ConnectionWriteTimeout: time.Duration(d.config.Yamux.ConnectionWriteTimeout),
		StreamCloseTimeout:     time.Duration(d.config.Yamux.StreamCloseTimeout),
		AcceptBacklog:          256,
		MaxStreamWindowSize:    524288,
		LogOutput:              os.Stderr,
	}

	// 创建Yamux服务端会话
	session, err := yamux.Server(conn, yamuxConfig)
	if err != nil {
		d.logger.Error("failed to create yamux session", err, map[string]interface{}{
			"clientID": clientID,
		})
		return
	}
	defer session.Close()

	// 保存yamux会话
	d.yamuxSessions[clientID] = session
	defer delete(d.yamuxSessions, clientID)

	// 保存客户端连接
	d.clientPool.Add(clientID, conn)
	defer d.clientPool.Remove(clientID)

	// 接受并处理yamux流
	for {
		select {
		case <-d.ctx.Done():
			return
		default:
			// 接受新的yamux流
			stream, err := session.Accept()
			if err != nil {
				d.logger.Debug("Client disconnected from data channel", map[string]interface{}{
					"clientID": clientID,
				})
				return
			}

			// 处理新的流
			go func() {
				defer stream.Close()
				// 如果设置了流处理器，则调用它
				if d.streamHandler != nil {
					d.streamHandler(clientID, stream)
				}
			}()
		}
	}
}

// cleanupConnections 清理过期连接
func (d *dataModule) cleanupConnections() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-d.ctx.Done():
			return
		case <-ticker.C:
			// 清理外部连接池中的过期连接
			for _, key := range d.externalPool.List() {
				conn := d.externalPool.Get(key)
				if conn != nil {
					// 检查连接是否活跃
					if isConnIdle(conn, d.externalPool.timeout) {
						d.externalPool.Remove(key)
					}
				}
			}
		}
	}
}

// forwardData 转发数据
func (d *dataModule) forwardData(externalConn, clientConn net.Conn, proxyName string) {
	// 通知客户端建立代理连接
	if err := d.sendProxyRequest(clientConn, proxyName); err != nil {
		d.logger.Error("failed to send proxy request", err, map[string]interface{}{
			"proxyName": proxyName,
		})
		return
	}

	// 双向转发数据
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := externalConn.Read(buf)
			if err != nil {
				break
			}
			if _, err := clientConn.Write(buf[:n]); err != nil {
				break
			}
		}
	}()

	buf := make([]byte, 4096)
	for {
		n, err := clientConn.Read(buf)
		if err != nil {
			break
		}
		if _, err := externalConn.Write(buf[:n]); err != nil {
			break
		}
	}
}

// sendProxyRequest 发送代理请求
func (d *dataModule) sendProxyRequest(clientConn net.Conn, proxyName string) error {
	// 构造代理请求
	request := []byte(fmt.Sprintf("PROXY %s\n", proxyName))
	_, err := clientConn.Write(request)
	return err
}

// parseClientInfo 解析客户端信息
func parseClientInfo(data []byte) (clientID, proxyName string, err error) {
	// 简单解析，实际实现需要更复杂的协议
	// 格式: "CLIENT_ID:PROXY_NAME"
	info := string(data)
	for i, c := range info {
		if c == ':' {
			clientID = info[:i]
			proxyName = info[i+1:]
			return
		}
	}
	err = fmt.Errorf("invalid client info format")
	return
}

// isConnIdle 检查连接是否空闲
func isConnIdle(conn net.Conn, timeout time.Duration) bool {
	// 设置读取超时
	conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))

	// 尝试读取数据
	buf := make([]byte, 1)
	_, err := conn.Read(buf)

	// 恢复读取超时
	conn.SetReadDeadline(time.Time{})

	// 如果是超时错误，说明连接空闲
	if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
		return true
	}

	return false
}
