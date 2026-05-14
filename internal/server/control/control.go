package control

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"

	"gpxtofsoc/pkg/conf"
)

// Client 客户端结构
type Client struct {
	ID            string            `json:"client_id"`
	ControlConn   net.Conn          `json:"-"`
	DataConn      net.Conn          `json:"-"`
	AuthToken     string            `json:"-"`
	Proxies       []ProxyConfig     `json:"proxies"`
	LastHeartbeat time.Time         `json:"last_heartbeat"`
	Status        string            `json:"status"`
	Metadata      map[string]string `json:"metadata"`
	P2PInfo       *P2PInfo          `json:"p2p_info,omitempty"`
	mu            sync.Mutex        `json:"-"` // 保护 ControlConn 的并发写入
}

// P2PInfo P2P信息
type P2PInfo struct {
	ClientID    string   `json:"client_id"`
	LocalAddrs  []string `json:"local_addrs"`
	PublicAddrs []string `json:"public_addrs"`
	RelayAddr   string   `json:"relay_addr"`
}

// ProxyConfig 代理配置
type ProxyConfig struct {
	Name        string            `json:"name"`
	Type        string            `json:"type"`
	RemoteAddr  string            `json:"remote_addr"`
	LocalAddr   string            `json:"local_addr,omitempty"`
	Auth        *ProxyAuth        `json:"auth,omitempty"`
	AllowCIDRs  []string          `json:"allow_cidrs"`
	IdleTimeout time.Duration     `json:"idle_timeout"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// ProxyAuth 代理认证信息
type ProxyAuth struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Message 消息结构
type Message struct {
	Type     string          `json:"type"`
	Token    string          `json:"token,omitempty"`
	ClientID string          `json:"client_id,omitempty"`
	Proxy    *ProxyConfig    `json:"proxy,omitempty"`
	Error    string          `json:"error,omitempty"`
	Success  bool            `json:"success,omitempty"`
	Data     json.RawMessage `json:"data,omitempty"`
}

// Controller 控制模块接口
type Controller interface {
	Start() error
	Stop() error
	RegisterClient(client *Client) error
	UnregisterClient(clientID string) error
	GetClient(clientID string) *Client
	ListClients() []*Client
	HandleMessage(client *Client, msg *Message) error
	SendMessage(client *Client, msg *Message) error
	SetMonitor(monitor Monitor)
	SetProxyModule(proxy ProxyModule)
	SetDataModule(data DataModule)
	GetClients() []*Client
	GetProxies() []ProxyConfig
	GetProxy(proxyName string) *ProxyConfig
	DisconnectClient(clientID string) error
	UnregisterProxy(proxyName string) error
}

// DataModule 数据模块接口
type DataModule interface {
	RegisterClient(clientID string, conn net.Conn)
	UnregisterClient(clientID string)
}

// ProxyModule 代理模块接口
type ProxyModule interface {
	RegisterProxy(clientID string, proxy ProxyConfig) error
	UnregisterProxy(clientID string, proxyName string) error
	UnregisterAllProxies(clientID string) error
}

// Monitor 监控模块接口
type Monitor interface {
	RegisterClient(clientID string)
	UnregisterClient(clientID string)
	UpdateClientHeartbeat(clientID string)
	RecordRequest(clientID, proxyName string, duration time.Duration, success bool)
}

// controller 控制模块实现
type controller struct {
	config             *conf.ServerConfig
	listener           net.Listener
	clients            map[string]*Client
	clientsMutex       sync.RWMutex
	heartbeatTTL       time.Duration
	ctx                context.Context
	cancel             context.CancelFunc
	onClientConnect    func(*Client) error
	onClientDisconnect func(*Client) error
	monitor            Monitor
	proxyModule        ProxyModule
	dataModule         DataModule
}

// NewController 创建控制模块实例
func NewController(config *conf.ServerConfig) Controller {
	ctx, cancel := context.WithCancel(context.Background())
	return &controller{
		config:       config,
		clients:      make(map[string]*Client),
		heartbeatTTL: time.Duration(config.HeartbeatTTL),
		ctx:          ctx,
		cancel:       cancel,
	}
}

// Start 启动控制模块
func (c *controller) Start() error {
	var err error
	c.listener, err = net.Listen("tcp", c.config.ControlBindAddr)
	if err != nil {
		return fmt.Errorf("failed to start control listener: %w", err)
	}

	go c.acceptConnections()
	go c.cleanupInactiveClients()

	return nil
}

// Stop 停止控制模块
func (c *controller) Stop() error {
	c.cancel()
	if c.listener != nil {
		c.listener.Close()
	}

	c.clientsMutex.Lock()
	for clientID, client := range c.clients {
		if client.ControlConn != nil {
			client.ControlConn.Close()
		}
		if client.DataConn != nil {
			client.DataConn.Close()
		}
		delete(c.clients, clientID)
	}
	c.clientsMutex.Unlock()

	return nil
}

// SetMonitor 设置监控模块
func (c *controller) SetMonitor(monitor Monitor) {
	c.monitor = monitor
}

// SetProxyModule 设置代理模块
func (c *controller) SetProxyModule(proxy ProxyModule) {
	c.proxyModule = proxy
}

// SetDataModule 设置数据模块
func (c *controller) SetDataModule(data DataModule) {
	c.dataModule = data
}

// RegisterClient 注册客户端
func (c *controller) RegisterClient(client *Client) error {
	c.clientsMutex.Lock()
	defer c.clientsMutex.Unlock()

	if existingClient, ok := c.clients[client.ID]; ok {
		// 关闭旧连接
		if existingClient.ControlConn != nil {
			existingClient.ControlConn.Close()
		}
		if existingClient.DataConn != nil {
			existingClient.DataConn.Close()
		}
	}

	c.clients[client.ID] = client
	client.LastHeartbeat = time.Now()
	client.Status = "online"

	// 通知监控模块
	if c.monitor != nil {
		c.monitor.RegisterClient(client.ID)
	}

	// 注册客户端连接到数据模块
	if c.dataModule != nil && client.ControlConn != nil {
		c.dataModule.RegisterClient(client.ID, client.ControlConn)
	}

	if c.onClientConnect != nil {
		return c.onClientConnect(client)
	}

	return nil
}

// UnregisterClient 注销客户端
func (c *controller) UnregisterClient(clientID string) error {
	c.clientsMutex.Lock()
	client, ok := c.clients[clientID]
	if ok {
		delete(c.clients, clientID)
	}
	c.clientsMutex.Unlock()

	// 注销客户端的所有代理
	if ok && c.proxyModule != nil {
		c.proxyModule.UnregisterAllProxies(clientID)
	}

	// 从数据模块中注销客户端连接
	if c.dataModule != nil {
		c.dataModule.UnregisterClient(clientID)
	}

	// 通知监控模块
	if ok && c.monitor != nil {
		c.monitor.UnregisterClient(clientID)
	}

	if ok && c.onClientDisconnect != nil {
		return c.onClientDisconnect(client)
	}

	return nil
}

// GetClient 获取客户端
func (c *controller) GetClient(clientID string) *Client {
	c.clientsMutex.RLock()
	defer c.clientsMutex.RUnlock()

	return c.clients[clientID]
}

// ListClients 列出所有客户端
func (c *controller) ListClients() []*Client {
	c.clientsMutex.RLock()
	defer c.clientsMutex.RUnlock()

	clients := make([]*Client, 0, len(c.clients))
	for _, client := range c.clients {
		clients = append(clients, client)
	}

	return clients
}

// GetClients 获取所有客户端（API使用）
func (c *controller) GetClients() []*Client {
	return c.ListClients()
}

// GetProxies 获取所有代理配置
func (c *controller) GetProxies() []ProxyConfig {
	c.clientsMutex.RLock()
	defer c.clientsMutex.RUnlock()

	var proxies []ProxyConfig
	for _, client := range c.clients {
		proxies = append(proxies, client.Proxies...)
	}

	return proxies
}

// GetProxy 根据名称获取代理配置
func (c *controller) GetProxy(proxyName string) *ProxyConfig {
	c.clientsMutex.RLock()
	defer c.clientsMutex.RUnlock()

	for _, client := range c.clients {
		for _, proxy := range client.Proxies {
			if proxy.Name == proxyName {
				return &proxy
			}
		}
	}

	return nil
}

// DisconnectClient 断开客户端连接
func (c *controller) DisconnectClient(clientID string) error {
	c.clientsMutex.Lock()
	client, ok := c.clients[clientID]
	if !ok {
		c.clientsMutex.Unlock()
		return fmt.Errorf("client not found")
	}

	// 关闭连接
	if client.ControlConn != nil {
		client.ControlConn.Close()
	}
	if client.DataConn != nil {
		client.DataConn.Close()
	}

	delete(c.clients, clientID)
	c.clientsMutex.Unlock()

	// 注销代理
	if c.proxyModule != nil {
		c.proxyModule.UnregisterAllProxies(clientID)
	}

	// 从数据模块注销
	if c.dataModule != nil {
		c.dataModule.UnregisterClient(clientID)
	}

	// 通知监控模块
	if c.monitor != nil {
		c.monitor.UnregisterClient(clientID)
	}

	return nil
}

// UnregisterProxy 根据名称注销代理
func (c *controller) UnregisterProxy(proxyName string) error {
	c.clientsMutex.RLock()
	var clientID string
	var found bool
	for id, client := range c.clients {
		for _, proxy := range client.Proxies {
			if proxy.Name == proxyName {
				clientID = id
				found = true
				break
			}
		}
		if found {
			break
		}
	}
	c.clientsMutex.RUnlock()

	if !found {
		return fmt.Errorf("proxy not found")
	}

	if c.proxyModule != nil {
		return c.proxyModule.UnregisterProxy(clientID, proxyName)
	}

	return nil
}

// HandleMessage 处理消息
func (c *controller) HandleMessage(client *Client, msg *Message) error {
	switch msg.Type {
	case "auth":
		return c.handleAuth(client, msg)
	case "heartbeat":
		return c.handleHeartbeat(client, msg)
	case "register_proxy":
		return c.handleRegisterProxy(client, msg)
	case "register_p2p_info":
		return c.handleRegisterP2PInfo(client, msg)
	case "get_p2p_info":
		return c.handleGetP2PInfo(client, msg)
	default:
		return fmt.Errorf("unknown message type: %s", msg.Type)
	}
}

// SendMessage 发送消息
func (c *controller) SendMessage(client *Client, msg *Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	data = append(data, '\n')

	// 使用互斥锁保护并发写入
	client.mu.Lock()
	defer client.mu.Unlock()

	_, err = client.ControlConn.Write(data)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	return nil
}

// acceptConnections 接受连接
func (c *controller) acceptConnections() {
	for {
		conn, err := c.listener.Accept()
		if err != nil {
			select {
			case <-c.ctx.Done():
				return
			default:
				// fmt.Printf("failed to accept connection: %v\n", err)
				continue
			}
		}

		// fmt.Printf("Accepted connection from %s\n", conn.RemoteAddr())
		go c.handleConnection(conn)
	}
}

// handleConnection 处理连接
func (c *controller) handleConnection(conn net.Conn) {
	defer conn.Close()

	client := &Client{
		ControlConn: conn,
		Status:      "connecting",
		Metadata:    make(map[string]string),
	}

	// fmt.Printf("Handling connection from %s\n", conn.RemoteAddr())

	// 读取消息
	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			// fmt.Printf("Connection closed from %s: %v\n", conn.RemoteAddr(), err)
			break
		}

		// fmt.Printf("Received %d bytes from %s: %s\n", n, conn.RemoteAddr(), string(buf[:n]))

		var msg Message
		if err := json.Unmarshal(buf[:n], &msg); err != nil {
			// fmt.Printf("Failed to parse message: %v\n", err)
			c.sendError(client, "invalid_message", "Invalid message format")
			continue
		}

		// fmt.Printf("Parsed message: %+v\n", msg)

		if err := c.HandleMessage(client, &msg); err != nil {
			// fmt.Printf("Failed to handle message: %v\n", err)
			c.sendError(client, "handle_message_failed", err.Error())
			continue
		}
	}

	// 连接关闭，注销客户端
	if client.ID != "" {
		// fmt.Printf("Unregistering client %s\n", client.ID)
		c.UnregisterClient(client.ID)
	}
}

// cleanupInactiveClients 清理不活跃的客户端
func (c *controller) cleanupInactiveClients() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-c.ctx.Done():
			return
		case <-ticker.C:
			c.clientsMutex.Lock()
			now := time.Now()
			for clientID, client := range c.clients {
				if now.Sub(client.LastHeartbeat) > c.heartbeatTTL {
					// 关闭连接
					if client.ControlConn != nil {
						client.ControlConn.Close()
					}
					if client.DataConn != nil {
						client.DataConn.Close()
					}
					// 注销客户端
					delete(c.clients, clientID)
				}
			}
			c.clientsMutex.Unlock()
		}
	}
}

// handleAuth 处理认证
func (c *controller) handleAuth(client *Client, msg *Message) error {
	if msg.Token != c.config.AuthToken {
		c.sendError(client, "auth_failed", "Invalid token")
		return fmt.Errorf("invalid token")
	}

	if msg.ClientID == "" {
		c.sendError(client, "auth_failed", "Client ID is required")
		return fmt.Errorf("client ID is required")
	}

	client.ID = msg.ClientID
	client.AuthToken = msg.Token
	client.Status = "online"
	client.LastHeartbeat = time.Now()

	// 注册客户端
	if err := c.RegisterClient(client); err != nil {
		c.sendError(client, "register_failed", err.Error())
		return err
	}

	// 发送认证成功响应
	c.sendSuccess(client, "auth_resp", nil)
	return nil
}

// handleHeartbeat 处理心跳
func (c *controller) handleHeartbeat(client *Client, msg *Message) error {
	client.LastHeartbeat = time.Now()
	client.Status = "online"

	// 通知监控模块更新心跳
	if c.monitor != nil {
		c.monitor.UpdateClientHeartbeat(client.ID)
	}

	// 发送心跳响应
	c.sendSuccess(client, "heartbeat_resp", nil)
	return nil
}

// handleRegisterProxy 处理注册代理
func (c *controller) handleRegisterProxy(client *Client, msg *Message) error {
	if msg.Proxy == nil {
		c.sendError(client, "invalid_proxy", "Proxy config is required")
		return fmt.Errorf("proxy config is required")
	}

	// 验证代理配置
	if err := c.validateProxyConfig(msg.Proxy); err != nil {
		c.sendError(client, "invalid_proxy", err.Error())
		return err
	}

	// 注册代理到代理模块
	if c.proxyModule != nil {
		if err := c.proxyModule.RegisterProxy(client.ID, *msg.Proxy); err != nil {
			c.sendError(client, "register_proxy_failed", err.Error())
			return err
		}
	}

	// 添加代理配置
	client.Proxies = append(client.Proxies, *msg.Proxy)

	// 发送注册成功响应
	c.sendSuccess(client, "register_proxy_resp", nil)
	return nil
}

// validateProxyConfig 验证代理配置
func (c *controller) validateProxyConfig(proxy *ProxyConfig) error {
	if proxy.Name == "" {
		return fmt.Errorf("proxy name is required")
	}

	if proxy.Type == "" {
		return fmt.Errorf("proxy type is required")
	}

	if proxy.RemoteAddr == "" {
		return fmt.Errorf("remote address is required")
	}

	if proxy.Type == "tcp" && proxy.LocalAddr == "" {
		return fmt.Errorf("local address is required for tcp proxy")
	}

	return nil
}

// handleRegisterP2PInfo 处理注册P2P信息
func (c *controller) handleRegisterP2PInfo(client *Client, msg *Message) error {
	// 解析P2P信息
	var p2pInfo P2PInfo
	if err := json.Unmarshal(msg.Data, &p2pInfo); err != nil {
		c.sendError(client, "register_p2p_info_failed", "Invalid P2P info format")
		return fmt.Errorf("invalid P2P info format: %w", err)
	}

	// 验证P2P信息
	if p2pInfo.ClientID == "" {
		c.sendError(client, "register_p2p_info_failed", "Client ID is required")
		return fmt.Errorf("client ID is required")
	}

	// 确保客户端ID匹配
	if p2pInfo.ClientID != client.ID {
		c.sendError(client, "register_p2p_info_failed", "Client ID mismatch")
		return fmt.Errorf("client ID mismatch")
	}

	// 更新客户端的P2P信息
	client.P2PInfo = &p2pInfo

	// 发送注册成功响应
	c.sendSuccess(client, "register_p2p_info_resp", nil)
	return nil
}

// handleGetP2PInfo 处理获取P2P信息
func (c *controller) handleGetP2PInfo(client *Client, msg *Message) error {
	// 解析消息，获取目标客户端ID
	var getP2PInfoMsg struct {
		TargetClientID string `json:"target_client_id"`
	}

	if err := json.Unmarshal(msg.Data, &getP2PInfoMsg); err != nil {
		c.sendError(client, "get_p2p_info_failed", "Invalid message format")
		return fmt.Errorf("invalid message format: %w", err)
	}

	targetClientID := getP2PInfoMsg.TargetClientID
	if targetClientID == "" {
		c.sendError(client, "get_p2p_info_failed", "Target client ID is required")
		return fmt.Errorf("target client ID is required")
	}

	// 获取目标客户端
	targetClient := c.GetClient(targetClientID)
	if targetClient == nil {
		c.sendError(client, "get_p2p_info_failed", "Target client not found")
		return fmt.Errorf("target client not found")
	}

	// 检查目标客户端是否有P2P信息
	if targetClient.P2PInfo == nil {
		c.sendError(client, "get_p2p_info_failed", "Target client has no P2P info")
		return fmt.Errorf("target client has no P2P info")
	}

	// 发送P2P信息
	c.sendSuccess(client, "get_p2p_info_resp", targetClient.P2PInfo)
	return nil
}

// sendError 发送错误消息
func (c *controller) sendError(client *Client, msgType, errorMsg string) {
	msg := &Message{
		Type:    msgType,
		Success: false,
		Error:   errorMsg,
	}
	c.SendMessage(client, msg)
}

// sendSuccess 发送成功消息
func (c *controller) sendSuccess(client *Client, msgType string, data interface{}) {
	var rawData json.RawMessage
	if data != nil {
		d, err := json.Marshal(data)
		if err == nil {
			rawData = d
		}
	}

	msg := &Message{
		Type:    msgType,
		Success: true,
		Data:    rawData,
	}
	c.SendMessage(client, msg)
}

// SetOnClientConnect 设置客户端连接回调
func (c *controller) SetOnClientConnect(callback func(*Client) error) {
	c.onClientConnect = callback
}

// SetOnClientDisconnect 设置客户端断开回调
func (c *controller) SetOnClientDisconnect(callback func(*Client) error) {
	c.onClientDisconnect = callback
}
