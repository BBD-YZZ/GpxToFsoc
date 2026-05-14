package control

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"time"

	"gpxtofsoc/internal/client/logger"
	"gpxtofsoc/internal/client/p2p"
	"gpxtofsoc/pkg/conf"
	"gpxtofsoc/pkg/transport"

	"github.com/hashicorp/yamux"
)

// Controller 客户端控制模块接口
type Controller interface {
	Start() error
	Stop() error
	RegisterProxy(proxy conf.ProxyConfig) error
	UnregisterProxy(proxyID string) error
	GetConnection() (io.ReadWriteCloser, error)
	RegisterP2PInfo(info p2p.P2PInfo) error
	GetP2PInfo(targetClientID string) (p2p.P2PInfo, error)
	SetStreamHandler(handler func(stream net.Conn))
	WaitForReady(timeout time.Duration) error
	IsReady() bool
}

// controller 客户端控制模块实现
type controller struct {
	config            *conf.ClientConfig
	logger            logger.Logger
	controlConn       transport.Conn
	dataConn          transport.Conn
	yamuxSession      *yamux.Session
	ctx               context.Context
	cancel            context.CancelFunc
	connected         bool
	authorized        bool
	heartbeatInterval time.Duration
	reconnectInterval time.Duration
	messageBuffer     bytes.Buffer
	p2pInfos          map[string]p2p.P2PInfo
	streamHandler     func(stream net.Conn) // 处理服务端主动打开的流
	readyChan         chan struct{}         // 连接就绪通知通道
	mu                sync.Mutex            // 保护消息发送的并发写入
}

// NewController 创建控制模块实例
func NewController(config *conf.ClientConfig, logger logger.Logger) Controller {
	ctx, cancel := context.WithCancel(context.Background())
	return &controller{
		config:            config,
		logger:            logger,
		ctx:               ctx,
		cancel:            cancel,
		connected:         false,
		authorized:        false,
		heartbeatInterval: 30 * time.Second,
		reconnectInterval: 5 * time.Second,
		p2pInfos:          make(map[string]p2p.P2PInfo),
		readyChan:         make(chan struct{}),
	}
}

// Start 启动控制模块
func (c *controller) Start() error {
	// c.logger.Info("Starting client control module", map[string]interface{}{
	// 	"server_control_addr": c.config.ServerControlAddr,
	// })

	// 启动连接管理
	go c.manageConnection()

	return nil
}

// Stop 停止控制模块
func (c *controller) Stop() error {
	// c.logger.Info("Stopping client control module", nil)
	c.cancel()
	if c.controlConn != nil {
		c.controlConn.Close()
	}
	if c.yamuxSession != nil {
		c.yamuxSession.Close()
	}
	if c.dataConn != nil {
		c.dataConn.Close()
	}
	return nil
}

// RegisterProxy 注册代理
func (c *controller) RegisterProxy(proxy conf.ProxyConfig) error {
	// 等待客户端连接并认证成功
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if c.connected && c.authorized {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}

	if !c.connected || !c.authorized {
		return fmt.Errorf("not connected or authorized")
	}

	// 构建注册代理消息
	message := map[string]interface{}{
		"type":  "register_proxy",
		"proxy": proxy,
	}

	// 发送消息
	if err := c.sendMessage(message); err != nil {
		return err
	}

	// 等待响应
	response, err := c.receiveMessageWithRetry()
	if err != nil {
		return err
	}

	// 解析响应
	responseType, ok := response["type"].(string)
	if !ok {
		return fmt.Errorf("invalid response: missing type field")
	}

	switch responseType {
	case "register_proxy_resp":
		if success, ok := response["success"].(bool); ok && success {
			c.logger.Debug("Proxy registered successfully", map[string]interface{}{
				"proxy_name": proxy.Name,
			})
			return nil
		} else {
			errorMsg := "unknown error"
			if errMsg, ok := response["error"].(string); ok {
				errorMsg = errMsg
			}
			return fmt.Errorf("failed to register proxy: %s", errorMsg)
		}
	case "register_proxy_failed", "handle_message_failed":
		errorMsg := "unknown error"
		if errMsg, ok := response["error"].(string); ok {
			errorMsg = errMsg
		}
		c.logger.Warn("Proxy registration failed", map[string]interface{}{
			"proxy_name": proxy.Name,
			"error":      errorMsg,
		})
		// 如果是重复注册错误，忽略它
		if errorMsg == fmt.Sprintf("proxy %s already registered for client %s", proxy.Name, c.config.ClientID) {
			return nil
		}
		return fmt.Errorf("failed to register proxy: %s", errorMsg)
	default:
		return fmt.Errorf("invalid response type: %s", responseType)
	}
}

// UnregisterProxy 注销代理
func (c *controller) UnregisterProxy(proxyID string) error {
	if !c.connected || !c.authorized {
		return fmt.Errorf("not connected or authorized")
	}

	// 构建注销代理消息
	message := map[string]interface{}{
		"type":     "unregister_proxy",
		"proxy_id": proxyID,
	}

	// 发送消息
	if err := c.sendMessage(message); err != nil {
		return err
	}

	// 等待响应
	response, err := c.receiveMessageWithRetry()
	if err != nil {
		return err
	}

	// 解析响应
	if responseType, ok := response["type"].(string); ok && responseType == "unregister_proxy_resp" {
		if success, ok := response["success"].(bool); ok && success {
			c.logger.Debug("Proxy unregistered successfully", map[string]interface{}{
				"proxy_id": proxyID,
			})
			return nil
		} else {
			errorMsg := "unknown error"
			if errMsg, ok := response["error"].(string); ok {
				errorMsg = errMsg
			}
			return fmt.Errorf("failed to unregister proxy: %s", errorMsg)
		}
	}

	return fmt.Errorf("invalid response")
}

// GetConnection 获取与服务端的连接
func (c *controller) GetConnection() (io.ReadWriteCloser, error) {
	if !c.connected || !c.authorized {
		return nil, fmt.Errorf("not connected or authorized")
	}
	if c.yamuxSession == nil {
		return nil, fmt.Errorf("yamux session not initialized")
	}
	// 打开一个新的yamux流
	stream, err := c.yamuxSession.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open yamux stream: %w", err)
	}
	return stream, nil
}

// SetStreamHandler 设置流处理器（处理服务端主动打开的流）
func (c *controller) SetStreamHandler(handler func(stream net.Conn)) {
	c.streamHandler = handler
}

// RegisterP2PInfo 注册P2P信息
func (c *controller) RegisterP2PInfo(info p2p.P2PInfo) error {
	if !c.connected || !c.authorized {
		return fmt.Errorf("not connected or authorized")
	}

	// 构建注册P2P信息消息
	p2pInfoData, err := json.Marshal(info)
	if err != nil {
		return fmt.Errorf("failed to marshal P2P info: %w", err)
	}

	message := map[string]interface{}{
		"type": "register_p2p_info",
		"data": json.RawMessage(p2pInfoData),
	}

	// 发送消息
	if err := c.sendMessage(message); err != nil {
		return err
	}

	// 等待响应
	response, err := c.receiveMessageWithRetry()
	if err != nil {
		return err
	}

	// 解析响应
	responseType, ok := response["type"].(string)
	if !ok {
		return fmt.Errorf("invalid response: missing type field")
	}

	switch responseType {
	case "register_p2p_info_resp":
		if success, ok := response["success"].(bool); ok && success {
			c.logger.Debug("P2P info registered successfully", nil)
			return nil
		} else {
			errorMsg := "unknown error"
			if errMsg, ok := response["error"].(string); ok {
				errorMsg = errMsg
			}
			return fmt.Errorf("failed to register P2P info: %s", errorMsg)
		}
	case "register_p2p_info_failed", "handle_message_failed":
		errorMsg := "unknown error"
		if errMsg, ok := response["error"].(string); ok {
			errorMsg = errMsg
		}
		c.logger.Warn("P2P info registration failed", map[string]interface{}{
			"error": errorMsg,
		})
		return fmt.Errorf("failed to register P2P info: %s", errorMsg)
	default:
		return fmt.Errorf("invalid response type: %s", responseType)
	}
}

// GetP2PInfo 获取目标客户端的P2P信息
func (c *controller) GetP2PInfo(targetClientID string) (p2p.P2PInfo, error) {
	if !c.connected || !c.authorized {
		return p2p.P2PInfo{}, fmt.Errorf("not connected or authorized")
	}

	// 构建获取P2P信息消息
	message := map[string]interface{}{
		"type":             "get_p2p_info",
		"target_client_id": targetClientID,
	}

	// 发送消息
	if err := c.sendMessage(message); err != nil {
		return p2p.P2PInfo{}, err
	}

	// 等待响应
	response, err := c.receiveMessageWithRetry()
	if err != nil {
		return p2p.P2PInfo{}, err
	}

	// 解析响应
	responseType, ok := response["type"].(string)
	if !ok {
		return p2p.P2PInfo{}, fmt.Errorf("invalid response: missing type field")
	}

	switch responseType {
	case "get_p2p_info_resp":
		if success, ok := response["success"].(bool); ok && success {
			// 解析P2P信息
			p2pInfoData, ok := response["p2p_info"].(map[string]interface{})
			if !ok {
				return p2p.P2PInfo{}, fmt.Errorf("invalid response: missing p2p_info field")
			}

			// 构建P2PInfo
			p2pInfo := p2p.P2PInfo{
				ClientID: targetClientID,
			}

			// 解析LocalAddrs
			if localAddrsData, ok := p2pInfoData["local_addrs"].([]interface{}); ok {
				for _, addr := range localAddrsData {
					if addrStr, ok := addr.(string); ok {
						p2pInfo.LocalAddrs = append(p2pInfo.LocalAddrs, addrStr)
					}
				}
			}

			// 解析PublicAddrs
			if publicAddrsData, ok := p2pInfoData["public_addrs"].([]interface{}); ok {
				for _, addr := range publicAddrsData {
					if addrStr, ok := addr.(string); ok {
						p2pInfo.PublicAddrs = append(p2pInfo.PublicAddrs, addrStr)
					}
				}
			}

			// 解析RelayAddr
			if relayAddr, ok := p2pInfoData["relay_addr"].(string); ok {
				p2pInfo.RelayAddr = relayAddr
			}

			// 缓存P2P信息
			c.p2pInfos[targetClientID] = p2pInfo

			c.logger.Info("P2P info retrieved successfully", map[string]interface{}{
				"target_client_id": targetClientID,
			})
			return p2pInfo, nil
		} else {
			errorMsg := "unknown error"
			if errMsg, ok := response["error"].(string); ok {
				errorMsg = errMsg
			}
			return p2p.P2PInfo{}, fmt.Errorf("failed to get P2P info: %s", errorMsg)
		}
	case "get_p2p_info_failed", "handle_message_failed":
		errorMsg := "unknown error"
		if errMsg, ok := response["error"].(string); ok {
			errorMsg = errMsg
		}
		c.logger.Warn("Failed to get P2P info", map[string]interface{}{
			"target_client_id": targetClientID,
			"error":            errorMsg,
		})
		return p2p.P2PInfo{}, fmt.Errorf("failed to get P2P info: %s", errorMsg)
	default:
		return p2p.P2PInfo{}, fmt.Errorf("invalid response type: %s", responseType)
	}
}

// manageConnection 管理与服务端的连接
func (c *controller) manageConnection() {
	for {
		select {
		case <-c.ctx.Done():
			return
		default:
			if !c.connected {
				if err := c.connect(); err != nil {
					c.logger.Error("Failed to connect to server", err, map[string]interface{}{
						"server_control_addr": c.config.ServerControlAddr,
					})
					time.Sleep(c.reconnectInterval)
					continue
				}

				if err := c.authenticate(); err != nil {
					c.logger.Error("Failed to authenticate", err, nil)
					c.controlConn.Close()
					c.connected = false
					time.Sleep(c.reconnectInterval)
					continue
				}

				if err := c.connectData(); err != nil {
					c.logger.Error("Failed to connect data channel", err, nil)
					c.controlConn.Close()
					if c.yamuxSession != nil {
						c.yamuxSession.Close()
					}
					if c.dataConn != nil {
						c.dataConn.Close()
					}
					c.connected = false
					time.Sleep(c.reconnectInterval)
					continue
				}

				// c.logger.Info("Connected and authorized", nil)
				c.connected = true
				c.authorized = true

				// 通知等待的goroutine连接已就绪
				select {
				case <-c.readyChan:
					// 通道已关闭或已有信号，无需发送
				default:
					close(c.readyChan)
				}

				// 启动心跳检测
				go c.heartbeat()
			}

			time.Sleep(1 * time.Second)
		}
	}
}

// connect 与服务端建立控制连接
func (c *controller) connect() error {
	c.logger.Debug("Connecting to server", map[string]interface{}{
		"server_control_addr": c.config.ServerControlAddr,
	})

	// 创建TLS传输层，从配置文件中读取TLS配置
	config := transport.DefaultConfig()
	config.TLS.Enable = c.config.TLS.Enable
	config.TLS.CertFile = c.config.TLS.CertFile
	config.TLS.KeyFile = c.config.TLS.KeyFile
	config.TLS.InsecureSkipVerify = c.config.TLS.InsecureSkipVerify
	trans, err := transport.NewTLSTransport(config)
	if err != nil {
		return err
	}

	// 建立控制连接
	conn, err := trans.Dial(c.config.ServerControlAddr)
	if err != nil {
		return err
	}

	c.controlConn = conn
	return nil
}

// connectData 与服务端建立数据连接
func (c *controller) connectData() error {
	c.logger.Debug("Connecting to data channel", map[string]interface{}{
		"server_data_addr": c.config.ServerDataAddr,
	})

	// 创建TLS传输层，从配置文件中读取TLS配置
	config := transport.DefaultConfig()
	config.TLS.Enable = c.config.TLS.Enable
	config.TLS.CertFile = c.config.TLS.CertFile
	config.TLS.KeyFile = c.config.TLS.KeyFile
	config.TLS.InsecureSkipVerify = c.config.TLS.InsecureSkipVerify
	tlsTrans, err := transport.NewTLSTransport(config)
	if err != nil {
		return err
	}

	// 建立底层连接
	conn, err := tlsTrans.Dial(c.config.ServerDataAddr)
	if err != nil {
		return err
	}

	// 配置Yamux
	yamuxConfig := &yamux.Config{
		KeepAliveInterval:      time.Duration(c.config.Yamux.KeepaliveInterval),
		ConnectionWriteTimeout: time.Duration(c.config.Yamux.ConnectionWriteTimeout),
		StreamCloseTimeout:     time.Duration(c.config.Yamux.StreamCloseTimeout),
		AcceptBacklog:          256,
		MaxStreamWindowSize:    524288,
		LogOutput:              os.Stderr,
	}

	// 创建Yamux客户端会话
	session, err := yamux.Client(conn, yamuxConfig)
	if err != nil {
		conn.Close()
		return fmt.Errorf("failed to create yamux session: %w", err)
	}

	c.dataConn = conn
	c.yamuxSession = session

	// 启动goroutine接受服务端主动打开的流
	go c.acceptServerStreams()

	// 发送客户端ID
	_, err = conn.Write([]byte(c.config.ClientID))
	if err != nil {
		session.Close()
		conn.Close()
		return fmt.Errorf("failed to send client ID: %w", err)
	}

	return nil
}

// acceptServerStreams 接受服务端主动打开的流
func (c *controller) acceptServerStreams() {
	for {
		select {
		case <-c.ctx.Done():
			return
		default:
			stream, err := c.yamuxSession.Accept()
			if err != nil {
				// session shutdown 是正常关闭，只记录 DEBUG
				c.logger.Debug("failed to accept stream from server", map[string]interface{}{
					"error": err.Error(),
				})
				return
			}

			if c.streamHandler != nil {
				go c.streamHandler(stream)
			}
		}
	}
}

// authenticate 进行身份认证
func (c *controller) authenticate() error {
	// c.logger.Info("Authenticating with server", nil)

	// 构建认证消息
	message := map[string]interface{}{
		"type":      "auth",
		"token":     c.config.AuthToken,
		"client_id": c.config.ClientID,
	}

	// 发送认证消息
	if err := c.sendMessage(message); err != nil {
		return err
	}

	// 接收认证响应
	response, err := c.receiveMessageWithRetry()
	if err != nil {
		return err
	}

	// 解析认证响应
	if responseType, ok := response["type"].(string); ok && responseType == "auth_resp" {
		if success, ok := response["success"].(bool); ok && success {
			// c.logger.Info("Authentication successful", nil)
			return nil
		} else {
			errorMsg := "unknown error"
			if errMsg, ok := response["error"].(string); ok {
				errorMsg = errMsg
			}
			return fmt.Errorf("authentication failed: %s", errorMsg)
		}
	}

	return fmt.Errorf("invalid authentication response")
}

// heartbeat 心跳检测
func (c *controller) heartbeat() {
	ticker := time.NewTicker(c.heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-c.ctx.Done():
			return
		case <-ticker.C:
			if !c.connected {
				return
			}

			// 发送心跳消息
			message := map[string]interface{}{
				"type": "heartbeat",
			}

			if err := c.sendMessage(message); err != nil {
				c.logger.Error("Failed to send heartbeat", err, nil)
				c.connected = false
				c.authorized = false
				c.controlConn.Close()
				if c.yamuxSession != nil {
					c.yamuxSession.Close()
				}
				if c.dataConn != nil {
					c.dataConn.Close()
				}
				// 清空消息缓冲区，避免脏数据影响下次连接
				c.messageBuffer.Reset()
				// 重新创建readyChan，以便下次连接成功时通知
				c.readyChan = make(chan struct{})
				return
			}

			// 接收心跳响应
			response, err := c.receiveMessageWithRetry()
			if err != nil {
				c.logger.Error("Failed to receive heartbeat response", err, nil)
				c.connected = false
				c.authorized = false
				c.controlConn.Close()
				if c.yamuxSession != nil {
					c.yamuxSession.Close()
				}
				if c.dataConn != nil {
					c.dataConn.Close()
				}
				// 清空消息缓冲区，避免脏数据影响下次连接
				c.messageBuffer.Reset()
				// 重新创建readyChan，以便下次连接成功时通知
				c.readyChan = make(chan struct{})
				return
			}

			// 解析心跳响应
			if responseType, ok := response["type"].(string); !ok || responseType != "heartbeat_resp" {
				c.logger.Error("Invalid heartbeat response", nil, map[string]interface{}{
					"response": response,
				})
				c.connected = false
				c.authorized = false
				c.controlConn.Close()
				if c.yamuxSession != nil {
					c.yamuxSession.Close()
				}
				if c.dataConn != nil {
					c.dataConn.Close()
				}
				// 重新创建readyChan，以便下次连接成功时通知
				c.readyChan = make(chan struct{})
				return
			}

			c.logger.Debug("Heartbeat successful", nil)
		}
	}
}

// sendMessage 发送消息
func (c *controller) sendMessage(message map[string]interface{}) error {
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}

	// 直接发送JSON数据，不添加长度前缀
	// 添加换行符以匹配服务器端的期望格式
	data = append(data, '\n')
	
	// 使用互斥锁保护并发写入
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if _, err := c.controlConn.Write(data); err != nil {
		return err
	}

	return nil
}

// receiveMessage 接收消息
func (c *controller) receiveMessage() (map[string]interface{}, error) {
	// 检查连接是否存在
	if c.controlConn == nil {
		return nil, fmt.Errorf("connection not established")
	}

	// 读取数据到缓冲区（增大缓冲区以避免消息截断）
	buf := make([]byte, 8192)
	n, err := c.controlConn.Read(buf)
	if err != nil {
		// 连接关闭错误，清空缓冲区
		c.messageBuffer.Reset()
		return nil, err
	}

	// 将数据添加到缓冲区
	c.messageBuffer.Write(buf[:n])

	// 查找换行符
	data := c.messageBuffer.Bytes()
	newlineIndex := bytes.IndexByte(data, '\n')

	if newlineIndex == -1 {
		// 没有找到完整的消息，继续等待
		return nil, fmt.Errorf("incomplete message")
	}

	// 提取第一条消息
	messageData := data[:newlineIndex]

	// 从缓冲区中移除已处理的消息
	remaining := data[newlineIndex+1:]
	c.messageBuffer.Reset()
	c.messageBuffer.Write(remaining)

	// 调试日志：打印接收到的数据
	c.logger.Debug("Received message data", map[string]interface{}{
		"data":   string(messageData),
		"length": len(messageData),
	})

	// 解析消息
	var message map[string]interface{}
	if err := json.Unmarshal(messageData, &message); err != nil {
		c.logger.Error("Failed to parse message", err, map[string]interface{}{
			"data": string(messageData),
		})
		// 清空缓冲区，避免脏数据影响后续解析
		c.messageBuffer.Reset()
		return nil, err
	}

	return message, nil
}

// receiveMessageWithRetry 接收消息，如果消息不完整则重试
func (c *controller) receiveMessageWithRetry() (map[string]interface{}, error) {
	// 设置超时时间，避免无限等待
	timeout := time.NewTimer(30 * time.Second)
	defer timeout.Stop()

	for {
		select {
		case <-timeout.C:
			c.messageBuffer.Reset()
			return nil, fmt.Errorf("receive message timeout")
		case <-c.ctx.Done():
			c.messageBuffer.Reset()
			return nil, fmt.Errorf("context cancelled")
		default:
			message, err := c.receiveMessage()
			if err != nil {
				if err.Error() == "incomplete message" {
					// 消息不完整，继续等待
					continue
				}
				return nil, err
			}
			return message, nil
		}
	}
}

// WaitForReady 等待连接和认证完成
func (c *controller) WaitForReady(timeout time.Duration) error {
	if c.connected && c.authorized {
		return nil
	}

	// 如果超时为0，进行非阻塞检查
	if timeout == 0 {
		select {
		case <-c.readyChan:
			return nil
		default:
			return fmt.Errorf("connection not ready")
		}
	}

	ctx, cancel := context.WithTimeout(c.ctx, timeout)
	defer cancel()

	select {
	case <-ctx.Done():
		return fmt.Errorf("timeout waiting for connection: %w", ctx.Err())
	case <-c.readyChan:
		return nil
	}
}

// IsReady 检查是否已连接并认证
func (c *controller) IsReady() bool {
	return c.connected && c.authorized
}
