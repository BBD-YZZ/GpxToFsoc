package proxy

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
	"golang.org/x/time/rate"

	"gpxtofsoc/internal/common/ratelimit"
	"gpxtofsoc/internal/server/control"
	"gpxtofsoc/internal/server/data"
	"gpxtofsoc/internal/server/logger"
	"gpxtofsoc/pkg/conf"
)

// isConnectionClosedError 检查错误是否是连接关闭错误
func isConnectionClosedError(err net.Error) bool {
	errStr := err.Error()
	return strings.Contains(errStr, "connection closed") ||
		strings.Contains(errStr, "forcibly closed by the remote host") ||
		strings.Contains(errStr, "broken pipe") ||
		strings.Contains(errStr, "connection reset by peer") ||
		strings.Contains(errStr, "connection reset") ||
		strings.Contains(errStr, "stream closed") ||
		strings.Contains(errStr, "use of closed network connection")
}

// ProxyModule 代理模块接口
type ProxyModule interface {
	Start() error
	Stop() error
	RegisterProxy(clientID string, proxy control.ProxyConfig) error
	UnregisterProxy(clientID string, proxyName string) error
	UnregisterAllProxies(clientID string) error
	SetMonitor(monitor control.Monitor)
}

// proxyModule 代理模块实现
type socks5Request struct {
	conn       net.Conn
	targetAddr string
	clientID   string
	proxyName  string
	stream     net.Conn
	used       bool
}

type httpRequest struct {
	conn       net.Conn
	targetAddr string
	clientID   string
	proxyName  string
	used       bool
}

type proxyModule struct {
	config           *conf.ServerConfig
	control          control.Controller
	data             data.DataModule
	logger           logger.Logger
	listeners        map[string]interface{}
	listenersMu      sync.RWMutex
	socks5Requests   []*socks5Request
	socks5RequestsMu sync.Mutex
	httpRequests     []*httpRequest
	httpRequestsMu   sync.Mutex
	ctx              context.Context
	cancel           context.CancelFunc
	monitor          control.Monitor
	rateLimiter      *ratelimit.RateLimiter
}

// NewProxyModule 创建代理模块实例
func NewProxyModule(config *conf.ServerConfig, control control.Controller, data data.DataModule, logger logger.Logger) ProxyModule {
	ctx, cancel := context.WithCancel(context.Background())

	// 使用配置中的速率限制，如果没有配置则使用默认值
	requestsPerSecond := config.RateLimit.RequestsPerSecond
	if requestsPerSecond <= 0 {
		requestsPerSecond = 100
	}
	burst := config.RateLimit.Burst
	if burst <= 0 {
		burst = 200
	}

	return &proxyModule{
		config:      config,
		control:     control,
		data:        data,
		logger:      logger,
		listeners:   make(map[string]interface{}),
		ctx:         ctx,
		cancel:      cancel,
		rateLimiter: ratelimit.NewRateLimiter(rate.Limit(requestsPerSecond), burst),
	}
}

// SetMonitor 设置监控模块
func (p *proxyModule) SetMonitor(monitor control.Monitor) {
	p.monitor = monitor
}

// Start 启动代理模块
func (p *proxyModule) Start() error {
	// 设置数据模块的流处理器
	p.data.SetStreamHandler(p.handleClientStream)
	return nil
}

// handleClientStream 处理客户端通过Yamux流发送的请求
// 注意：SOCKS5和HTTP代理现在由服务端主动打开流，这个函数只处理TCP代理
func (p *proxyModule) handleClientStream(clientID string, stream net.Conn) {
	defer stream.Close()

	// 读取客户端发送的请求（格式：tcp|proxyName\n）
	reader := bufio.NewReader(stream)
	line, err := reader.ReadString('\n')
	if err != nil {
		// EOF 是正常的连接关闭，只记录 Debug 级别
		if err == io.EOF {
			p.logger.Debug("failed to read proxy request", map[string]interface{}{
				"clientID": clientID,
			})
		} else {
			p.logger.Error("failed to read proxy request", err, map[string]interface{}{
				"clientID": clientID,
			})
		}
		return
	}
	line = strings.TrimSpace(line)

	// 解析请求格式
	parts := strings.SplitN(line, "|", 2)
	if len(parts) != 2 || parts[0] != "tcp" {
		p.logger.Error("invalid TCP proxy request format", nil, map[string]interface{}{
			"clientID": clientID,
			"request":  line,
		})
		return
	}

	proxyName := parts[1]

	p.logger.Debug("Received TCP proxy connection from client", map[string]interface{}{
		"proxyName": proxyName,
		"clientID":  clientID,
	})

	// 生成监听器键（格式：clientID:proxyName）
	listenerKey := fmt.Sprintf("%s:%s", clientID, proxyName)

	// 查找对应的TCP代理监听
	p.listenersMu.RLock()
	listenerIface, ok := p.listeners[listenerKey]
	p.listenersMu.RUnlock()

	if !ok {
		p.logger.Error("proxy listener not found", nil, map[string]interface{}{
			"proxyName":   proxyName,
			"clientID":    clientID,
			"listenerKey": listenerKey,
		})
		return
	}

	// 类型断言为 net.Listener
	listener, ok := listenerIface.(net.Listener)
	if !ok {
		p.logger.Error("proxy listener is not a TCP listener", nil, map[string]interface{}{
			"proxyName": proxyName,
			"clientID":  clientID,
		})
		return
	}

	// 接受外部连接
	externalConn, err := listener.Accept()
	if err != nil {
		p.logger.Error("failed to accept external connection", err, map[string]interface{}{
			"proxyName": proxyName,
		})
		return
	}
	defer externalConn.Close()

	p.logger.Debug("Starting TCP data forwarding", map[string]interface{}{
		"clientID":  clientID,
		"proxyName": proxyName,
	})

	// 双向数据转发
	done := make(chan struct{})

	// 外部连接到stream
	go func() {
		defer close(done)
		_, err := io.Copy(stream, externalConn)
		if err != nil {
			if netErr, ok := err.(net.Error); !ok || !isConnectionClosedError(netErr) {
				p.logger.Error("External to stream copy error", err, map[string]interface{}{
					"clientID":  clientID,
					"proxyName": proxyName,
				})
			}
		}
	}()

	// stream到外部连接
	go func() {
		_, err := io.Copy(externalConn, stream)
		if err != nil {
			if netErr, ok := err.(net.Error); !ok || !isConnectionClosedError(netErr) {
				p.logger.Error("Stream to external copy error", err, map[string]interface{}{
					"clientID":  clientID,
					"proxyName": proxyName,
				})
			}
		}
		<-done
	}()

	<-done

	p.logger.Debug("TCP data forwarding completed", map[string]interface{}{
		"clientID":  clientID,
		"proxyName": proxyName,
	})
}

// handleSOCKS5DataForwarding 处理SOCKS5数据转发
func (p *proxyModule) handleSOCKS5DataForwarding(stream net.Conn, socks5Req *socks5Request, clientID, targetAddr string) {
	defer socks5Req.conn.Close()

	// 连接到目标服务器
	targetConn, err := net.Dial("tcp", targetAddr)
	if err != nil {
		p.logger.Error("failed to connect to target server", err, map[string]interface{}{
			"targetAddr": targetAddr,
			"clientID":   clientID,
		})
		stream.Write([]byte{0x05, 0x05, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00})
		return
	}
	defer targetConn.Close()

	// 发送成功响应
	stream.Write([]byte{0x05, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00})
	socks5Req.conn.Write([]byte{0x05, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00})

	// 开始数据转发
	p.logger.Debug("Starting SOCKS5 data forwarding", map[string]interface{}{
		"clientID":   clientID,
		"targetAddr": targetAddr,
	})

	// 使用4KB缓冲区降低延迟
	buf1 := make([]byte, 4*1024)
	buf2 := make([]byte, 4*1024)

	// 双向数据转发
	done := make(chan struct{})

	// 客户端stream到目标服务器
	go func() {
		defer close(done)
		_, err := io.CopyBuffer(targetConn, stream, buf1)
		if err != nil {
			if netErr, ok := err.(net.Error); !ok || !isConnectionClosedError(netErr) {
				p.logger.Error("Client to target copy error", err, map[string]interface{}{
					"clientID":   clientID,
					"targetAddr": targetAddr,
				})
			}
		}
	}()

	// 目标服务器到客户端stream
	go func() {
		_, err := io.CopyBuffer(stream, targetConn, buf2)
		if err != nil {
			if netErr, ok := err.(net.Error); !ok || !isConnectionClosedError(netErr) {
				p.logger.Error("Target to client copy error", err, map[string]interface{}{
					"clientID":   clientID,
					"targetAddr": targetAddr,
				})
			}
		}
		<-done
	}()

	<-done

	p.logger.Debug("SOCKS5 data forwarding completed", map[string]interface{}{
		"clientID":   clientID,
		"targetAddr": targetAddr,
	})
}

// handleHTTPDataForwarding 处理HTTP数据转发
func (p *proxyModule) handleHTTPDataForwarding(stream net.Conn, httpReq *httpRequest, clientID, targetAddr string) {
	defer httpReq.conn.Close()

	// 连接到目标服务器
	targetConn, err := net.Dial("tcp", targetAddr)
	if err != nil {
		p.logger.Error("failed to connect to target server", err, map[string]interface{}{
			"targetAddr": targetAddr,
			"clientID":   clientID,
		})
		stream.Write([]byte("HTTP/1.1 502 Bad Gateway\r\n\r\n"))
		return
	}
	defer targetConn.Close()

	// 发送成功响应
	stream.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))

	// 开始数据转发
	p.logger.Debug("Starting HTTP data forwarding", map[string]interface{}{
		"clientID":   clientID,
		"targetAddr": targetAddr,
	})

	// 使用4KB缓冲区降低延迟
	buf1 := make([]byte, 4*1024)
	buf2 := make([]byte, 4*1024)

	// 双向数据转发
	done := make(chan struct{})

	// 客户端stream到目标服务器
	go func() {
		defer close(done)
		_, err := io.CopyBuffer(targetConn, stream, buf1)
		if err != nil {
			if netErr, ok := err.(net.Error); !ok || !isConnectionClosedError(netErr) {
				p.logger.Error("Client to target copy error", err, map[string]interface{}{
					"clientID":   clientID,
					"targetAddr": targetAddr,
				})
			}
		}
	}()

	// 目标服务器到客户端stream
	go func() {
		_, err := io.CopyBuffer(stream, targetConn, buf2)
		if err != nil {
			if netErr, ok := err.(net.Error); !ok || !isConnectionClosedError(netErr) {
				p.logger.Error("Target to client copy error", err, map[string]interface{}{
					"clientID":   clientID,
					"targetAddr": targetAddr,
				})
			}
		}
		<-done
	}()

	<-done

	p.logger.Debug("HTTP data forwarding completed", map[string]interface{}{
		"clientID":   clientID,
		"targetAddr": targetAddr,
	})
}

// Stop 停止代理模块
func (p *proxyModule) Stop() error {
	p.cancel()

	// 关闭所有监听器
	p.listenersMu.Lock()
	for _, listenerIface := range p.listeners {
		switch v := listenerIface.(type) {
		case net.Listener:
			v.Close()
		case net.PacketConn:
			v.Close()
		}
	}
	p.listeners = make(map[string]interface{})
	p.listenersMu.Unlock()

	return nil
}

// RegisterProxy 注册代理
func (p *proxyModule) RegisterProxy(clientID string, proxy control.ProxyConfig) error {
	// 生成监听器键
	listenerKey := fmt.Sprintf("%s:%s", clientID, proxy.Name)

	// 检查是否已经存在该代理的监听器
	p.listenersMu.RLock()
	if _, ok := p.listeners[listenerKey]; ok {
		p.listenersMu.RUnlock()
		return fmt.Errorf("proxy %s already registered for client %s", proxy.Name, clientID)
	}
	p.listenersMu.RUnlock()

	// 根据代理类型创建监听器
	if proxy.Type == "udp" {
		// UDP 使用 PacketConn
		conn, err := net.ListenPacket("udp", proxy.RemoteAddr)
		if err != nil {
			return fmt.Errorf("failed to listen on %s: %w", proxy.RemoteAddr, err)
		}

		// 保存监听器
		p.listenersMu.Lock()
		p.listeners[listenerKey] = conn
		p.listenersMu.Unlock()

		// 启动接受UDP数据包的goroutine
		go p.acceptUDPConnections(conn, clientID, proxy.Name)
	} else {
		// TCP 使用普通 Listener
		listener, err := net.Listen("tcp", proxy.RemoteAddr)
		if err != nil {
			return fmt.Errorf("failed to listen on %s: %w", proxy.RemoteAddr, err)
		}

		// 保存监听器
		p.listenersMu.Lock()
		p.listeners[listenerKey] = listener
		p.listenersMu.Unlock()

		// 启动接受连接的goroutine
		go p.acceptConnections(listener, clientID, proxy.Name, proxy.Type)
	}

	return nil
}

// UnregisterProxy 注销代理
func (p *proxyModule) UnregisterProxy(clientID string, proxyName string) error {
	// 生成监听器键
	listenerKey := fmt.Sprintf("%s:%s", clientID, proxyName)

	// 关闭并移除监听器
	p.listenersMu.Lock()
	if listenerIface, ok := p.listeners[listenerKey]; ok {
		switch v := listenerIface.(type) {
		case net.Listener:
			v.Close()
		case net.PacketConn:
			v.Close()
		}
		delete(p.listeners, listenerKey)
	}
	p.listenersMu.Unlock()

	return nil
}

// UnregisterAllProxies 注销客户端的所有代理
func (p *proxyModule) UnregisterAllProxies(clientID string) error {
	// 查找并关闭该客户端的所有监听器
	p.listenersMu.Lock()
	for key, listenerIface := range p.listeners {
		if len(key) > len(clientID) && key[:len(clientID)] == clientID && key[len(clientID)] == ':' {
			switch v := listenerIface.(type) {
			case net.Listener:
				v.Close()
			case net.PacketConn:
				v.Close()
			}
			delete(p.listeners, key)
		}
	}
	p.listenersMu.Unlock()

	return nil
}

// acceptConnections 接受连接
func (p *proxyModule) acceptConnections(listener net.Listener, clientID string, proxyName string, proxyType string) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-p.ctx.Done():
				return
			default:
				if netErr, ok := err.(net.Error); ok && netErr.Temporary() {
					p.logger.Warn("failed to accept connection", map[string]interface{}{
						"error": err.Error(),
					})
					continue
				}
				return
			}
		}

		// 速率限制检查
		if !p.rateLimiter.Allow() {
			p.logger.Debug("Request rate limited", map[string]interface{}{
				"clientID":  clientID,
				"proxyName": proxyName,
			})
			conn.Close()
			continue
		}

		// 根据代理类型处理连接
		switch proxyType {
		case "socks5":
			go p.handleSOCKS5Connection(conn, clientID, proxyName)
		case "http":
			go p.handleHTTPConnection(conn, clientID, proxyName)
		default:
			go p.handleExternalConnection(conn, clientID, proxyName)
		}
	}
}

// handleSOCKS5Connection 处理SOCKS5代理连接
func (p *proxyModule) handleSOCKS5Connection(conn net.Conn, clientID string, proxyName string) {
	defer conn.Close()

	// 记录请求开始时间
	startTime := time.Now()
	success := false

	defer func() {
		// 记录请求统计
		if p.monitor != nil {
			p.monitor.RecordRequest(clientID, proxyName, time.Since(startTime), success)
		}
	}()

	// 获取代理配置
	var auth *control.ProxyAuth
	client := p.control.GetClient(clientID)
	if client != nil {
		for _, proxy := range client.Proxies {
			if proxy.Name == proxyName {
				auth = proxy.Auth
				break
			}
		}
	}

	// 处理SOCKS5握手
	if err := p.handleSOCKS5Handshake(conn, auth); err != nil {
		// 非SOCKS5客户端连接（HTTP、SSH等误连到SOCKS5端口），这是正常情况，只记录DEBUG级别
		p.logger.Debug("Non-SOCKS5 client attempted connection", map[string]interface{}{
			"clientID":  clientID,
			"proxyName": proxyName,
			"error":     err.Error(),
		})
		return
	}

	// 读取目标地址
	targetAddr, err := p.readSOCKS5Target(conn)
	if err != nil {
		p.logger.Error("failed to read SOCKS5 target", err, map[string]interface{}{
			"clientID":  clientID,
			"proxyName": proxyName,
		})
		return
	}

	p.logger.Debug("SOCKS5 connection request", map[string]interface{}{
		"targetAddr": targetAddr,
		"clientID":   clientID,
		"proxyName":  proxyName,
	})

	// 获取客户端的yamux会话
	session := p.data.GetYamuxSession(clientID)
	if session == nil {
		p.logger.Error("client yamux session not found", nil, map[string]interface{}{
			"clientID": clientID,
		})
		return
	}

	// 打开一个新的yamux流到客户端
	stream, err := session.Open()
	if err != nil {
		p.logger.Error("failed to open yamux stream", err, map[string]interface{}{
			"clientID": clientID,
		})
		return
	}
	defer stream.Close()

	// 发送目标地址给客户端（格式：proxyName|targetAddr\n）
	if _, err := fmt.Fprintf(stream, "%s|%s\n", proxyName, targetAddr); err != nil {
		p.logger.Error("failed to send target address", err, map[string]interface{}{
			"targetAddr": targetAddr,
			"clientID":   clientID,
		})
		return
	}

	// 读取客户端的响应（SOCKS5成功响应）
	response := make([]byte, 10)
	if _, err := io.ReadFull(stream, response); err != nil {
		p.logger.Error("failed to read client response", err, map[string]interface{}{
			"clientID": clientID,
		})
		return
	}

	// 检查响应是否成功
	if response[0] != 0x05 || response[1] != 0x00 {
		// 获取SOCKS5响应码描述
		respCode := response[1]
		respDesc := getSOCKSErrorCodeDesc(respCode)

		p.logger.Debug("client returned error response", map[string]interface{}{
			"clientID":   clientID,
			"response":   fmt.Sprintf("%#v", response),
			"error_code": int(respCode),
			"error_desc": respDesc,
		})

		// 转发错误响应给原始SOCKS5客户端
		conn.Write(response)
		return
	}

	// 发送成功响应给原始SOCKS5客户端
	conn.Write([]byte{0x05, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00})

	p.logger.Debug("Starting SOCKS5 data forwarding", map[string]interface{}{
		"clientID":   clientID,
		"targetAddr": targetAddr,
	})

	// 双向数据转发
	done := make(chan struct{})

	// 客户端到stream
	go func() {
		defer close(done)
		_, err := io.Copy(stream, conn)
		if err != nil {
			if netErr, ok := err.(net.Error); !ok || !isConnectionClosedError(netErr) {
				p.logger.Error("Client to stream copy error", err, map[string]interface{}{
					"clientID":   clientID,
					"targetAddr": targetAddr,
				})
			}
		}
	}()

	// stream到客户端
	go func() {
		_, err := io.Copy(conn, stream)
		if err != nil {
			if netErr, ok := err.(net.Error); !ok || !isConnectionClosedError(netErr) {
				p.logger.Error("Stream to client copy error", err, map[string]interface{}{
					"clientID":   clientID,
					"targetAddr": targetAddr,
				})
			}
		}
		<-done
	}()

	<-done

	p.logger.Debug("SOCKS5 data forwarding completed", map[string]interface{}{
		"clientID":   clientID,
		"targetAddr": targetAddr,
	})

	// 标记请求成功
	success = true
}

// handleHTTPConnection 处理HTTP代理连接
func (p *proxyModule) handleHTTPConnection(conn net.Conn, clientID string, proxyName string) {
	defer conn.Close()

	// 记录请求开始时间
	startTime := time.Now()
	success := false

	defer func() {
		// 记录请求统计
		if p.monitor != nil {
			p.monitor.RecordRequest(clientID, proxyName, time.Since(startTime), success)
		}
	}()

	// 使用缓冲读取请求，保存原始数据以便转发
	var requestBuffer bytes.Buffer
	reader := bufio.NewReader(io.TeeReader(conn, &requestBuffer))

	// 读取HTTP请求
	request, err := http.ReadRequest(reader)
	if err != nil {
		p.logger.Error("failed to read HTTP request", err, map[string]interface{}{
			"clientID":  clientID,
			"proxyName": proxyName,
		})
		return
	}

	// 获取目标地址
	targetAddr := request.Host
	if request.Method == http.MethodConnect {
		targetAddr = request.Host
	} else {
		targetAddr = request.URL.Host
		if targetAddr == "" {
			targetAddr = request.Host
		}
	}

	// 添加端口
	if !strings.Contains(targetAddr, ":") {
		if request.Method == http.MethodConnect {
			targetAddr += ":443"
		} else {
			targetAddr += ":80"
		}
	}

	p.logger.Debug("HTTP connection request", map[string]interface{}{
		"targetAddr": targetAddr,
		"clientID":   clientID,
		"proxyName":  proxyName,
	})

	// 获取客户端的yamux会话
	session := p.data.GetYamuxSession(clientID)
	if session == nil {
		p.logger.Error("client yamux session not found", nil, map[string]interface{}{
			"clientID": clientID,
		})
		return
	}

	// 打开一个新的yamux流到客户端
	stream, err := session.Open()
	if err != nil {
		p.logger.Error("failed to open yamux stream", err, map[string]interface{}{
			"clientID": clientID,
		})
		return
	}
	defer stream.Close()

	// 发送目标地址给客户端（格式：proxyName|targetAddr\n）
	if _, err := fmt.Fprintf(stream, "%s|%s\n", proxyName, targetAddr); err != nil {
		p.logger.Error("failed to send target address", err, map[string]interface{}{
			"targetAddr": targetAddr,
			"clientID":   clientID,
		})
		return
	}

	// 读取客户端的响应
	responseReader := bufio.NewReader(stream)
	response, err := responseReader.ReadString('\n')
	if err != nil {
		p.logger.Error("failed to read client response", err, map[string]interface{}{
			"clientID": clientID,
		})
		return
	}
	response = strings.TrimSpace(response)

	// 检查响应是否成功
	if response != "HTTP/1.1 200 OK" {
		p.logger.Debug("client returned error response", map[string]interface{}{
			"clientID": clientID,
			"response": response,
		})
		return
	}

	// 发送成功响应给原始HTTP客户端
	if request.Method == http.MethodConnect {
		conn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))
	}

	p.logger.Debug("Starting HTTP data forwarding", map[string]interface{}{
		"clientID":   clientID,
		"targetAddr": targetAddr,
	})

	// 双向数据转发
	done := make(chan struct{})

	// 客户端到stream（先发送已缓冲的请求数据）
	go func() {
		defer close(done)
		// 先发送已缓冲的请求数据
		if requestBuffer.Len() > 0 {
			stream.Write(requestBuffer.Bytes())
		}
		// 继续转发后续数据
		_, err := io.Copy(stream, conn)
		if err != nil {
			if netErr, ok := err.(net.Error); !ok || !isConnectionClosedError(netErr) {
				p.logger.Error("Client to stream copy error", err, map[string]interface{}{
					"clientID":   clientID,
					"targetAddr": targetAddr,
				})
			}
		}
	}()

	// stream到客户端
	go func() {
		_, err := io.Copy(conn, stream)
		if err != nil {
			if netErr, ok := err.(net.Error); !ok || !isConnectionClosedError(netErr) {
				p.logger.Error("Stream to client copy error", err, map[string]interface{}{
					"clientID":   clientID,
					"targetAddr": targetAddr,
				})
			}
		}
		<-done
	}()

	<-done

	p.logger.Debug("HTTP data forwarding completed", map[string]interface{}{
		"clientID":   clientID,
		"targetAddr": targetAddr,
	})

	// 标记请求成功
	success = true
}

// handleSOCKS5Handshake 处理SOCKS5握手
func (p *proxyModule) handleSOCKS5Handshake(conn net.Conn, auth *control.ProxyAuth) error {
	// 设置读取超时
	conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	defer conn.SetReadDeadline(time.Time{})

	// 读取握手请求
	head := make([]byte, 2)
	if _, err := io.ReadFull(conn, head); err != nil {
		return fmt.Errorf("failed to read handshake: %w", err)
	}
	if head[0] != 0x05 {
		// 非SOCKS5协议（可能是HTTP、SSH或其他协议误连到SOCKS5端口）
		// 检测常见HTTP方法的首字符
		isHTTPMethod := head[0] == 'G' || // GET
			head[0] == 'H' || // HEAD, HTTP
			head[0] == 'P' || // POST, PUT, PATCH, OPTIONS
			head[0] == 'D' || // DELETE
			head[0] == 'C' || // CONNECT
			head[0] == 'T' || // TRACE
			head[0] == 'O' // OPTIONS

		if isHTTPMethod {
			conn.Write([]byte("HTTP/1.1 405 Method Not Allowed\r\nConnection: close\r\n\r\n"))
		}
		return fmt.Errorf("non-SOCKS5 client: %d", head[0])
	}

	methodCount := int(head[1])
	methods := make([]byte, methodCount)
	if _, err := io.ReadFull(conn, methods); err != nil {
		return err
	}

	// 选择认证方法（支持用户名/密码认证）
	selected := byte(0xFF)
	// 如果配置了认证信息，只支持用户名/密码认证
	if auth != nil && auth.Username != "" && auth.Password != "" {
		for _, m := range methods {
			if m == 0x02 {
				selected = 0x02
				break
			}
		}
	} else {
		// 如果没有配置认证，支持无需认证
		for _, m := range methods {
			if m == 0x00 {
				selected = 0x00
				break
			}
		}
	}

	if selected == 0xFF {
		conn.Write([]byte{0x05, 0xFF})
		if auth != nil && auth.Username != "" && auth.Password != "" {
			return fmt.Errorf("username/password auth required")
		}
		return fmt.Errorf("no acceptable auth methods")
	}

	// 发送认证方法选择
	if _, err := conn.Write([]byte{0x05, selected}); err != nil {
		return err
	}

	// 如果需要认证，进行认证
	if selected == 0x02 && auth != nil {
		if err := p.authSOCKS5(conn, auth); err != nil {
			return err
		}
	}

	return nil
}

// authSOCKS5 处理SOCKS5用户名/密码认证
func (pm *proxyModule) authSOCKS5(conn net.Conn, auth *control.ProxyAuth) error {
	h := make([]byte, 2)
	if _, err := io.ReadFull(conn, h); err != nil {
		return err
	}
	if h[0] != 0x01 {
		return fmt.Errorf("invalid auth version")
	}
	uLen := int(h[1])
	u := make([]byte, uLen)
	if _, err := io.ReadFull(conn, u); err != nil {
		return err
	}
	pLen := make([]byte, 1)
	if _, err := io.ReadFull(conn, pLen); err != nil {
		return err
	}
	password := make([]byte, int(pLen[0]))
	if _, err := io.ReadFull(conn, password); err != nil {
		return err
	}

	// 验证用户名和密码
	username := string(u)
	if username == auth.Username && string(password) == auth.Password {
		conn.Write([]byte{0x01, 0x00})
		return nil
	}

	conn.Write([]byte{0x01, 0x01})
	return fmt.Errorf("auth failed")
}

// readSOCKS5Target 读取SOCKS5目标地址
func (p *proxyModule) readSOCKS5Target(conn net.Conn) (string, error) {
	head := make([]byte, 4)
	if _, err := io.ReadFull(conn, head); err != nil {
		return "", err
	}
	if head[0] != 0x05 || head[1] != 0x01 {
		return "", fmt.Errorf("unsupported command")
	}

	atyp := head[3]
	switch atyp {
	case 0x01:
		raw := make([]byte, 6)
		if _, err := io.ReadFull(conn, raw); err != nil {
			return "", err
		}
		host := net.IPv4(raw[0], raw[1], raw[2], raw[3]).String()
		port := int(raw[4])<<8 | int(raw[5])
		return fmt.Sprintf("%s:%d", host, port), nil
	case 0x03:
		sz := make([]byte, 1)
		if _, err := io.ReadFull(conn, sz); err != nil {
			return "", err
		}
		d := make([]byte, int(sz[0]))
		if _, err := io.ReadFull(conn, d); err != nil {
			return "", err
		}
		p := make([]byte, 2)
		if _, err := io.ReadFull(conn, p); err != nil {
			return "", err
		}
		port := int(p[0])<<8 | int(p[1])
		return fmt.Sprintf("%s:%d", string(d), port), nil
	default:
		return "", fmt.Errorf("unsupported atyp: %d", atyp)
	}
}

// handleExternalConnection 处理外部连接
func (p *proxyModule) handleExternalConnection(conn net.Conn, clientID string, proxyName string) {
	defer conn.Close()

	// 记录请求开始时间
	startTime := time.Now()
	success := false

	defer func() {
		// 记录请求统计
		if p.monitor != nil {
			p.monitor.RecordRequest(clientID, proxyName, time.Since(startTime), success)
		}
	}()

	// 获取客户端的yamux会话
	session := p.data.GetYamuxSession(clientID)
	if session == nil {
		p.logger.Error("client not found or yamux session not initialized", nil, map[string]interface{}{
			"clientID": clientID,
		})
		return
	}

	// 打开一个新的yamux流
	stream, err := session.Open()
	if err != nil {
		p.logger.Error("failed to open yamux stream", err, map[string]interface{}{
			"clientID": clientID,
		})
		return
	}
	defer stream.Close()

	// 发送TCP代理标识给客户端（格式：tcp|proxyName\n）
	if _, err := fmt.Fprintf(stream, "tcp|%s\n", proxyName); err != nil {
		p.logger.Error("failed to send proxy name", err, map[string]interface{}{
			"clientID":  clientID,
			"proxyName": proxyName,
		})
		return
	}

	p.logger.Debug("Starting TCP data forwarding", map[string]interface{}{
		"clientID":  clientID,
		"proxyName": proxyName,
	})

	// 使用4KB缓冲区降低延迟（适合交互式协议如RDP）
	buf1 := make([]byte, 4*1024)
	buf2 := make([]byte, 4*1024)

	// 使用 errgroup 管理并发
	eg, ctx := errgroup.WithContext(p.ctx)

	// 外部连接到客户端stream
	eg.Go(func() error {
		_, err := io.CopyBuffer(stream, conn, buf1)
		if err != nil {
			// 忽略连接关闭错误
			if netErr, ok := err.(net.Error); !ok || !isConnectionClosedError(netErr) {
				p.logger.Error("External to client copy error", err, map[string]interface{}{
					"clientID":  clientID,
					"proxyName": proxyName,
				})
				return err
			}
		}
		return nil
	})

	// 客户端stream到外部连接
	eg.Go(func() error {
		_, err := io.CopyBuffer(conn, stream, buf2)
		if err != nil {
			// 忽略连接关闭错误
			if netErr, ok := err.(net.Error); !ok || !isConnectionClosedError(netErr) {
				p.logger.Error("Client to external copy error", err, map[string]interface{}{
					"clientID":  clientID,
					"proxyName": proxyName,
				})
				return err
			}
		}
		return nil
	})

	// 等待所有goroutine完成
	select {
	case <-ctx.Done():
		p.logger.Debug("TCP data forwarding cancelled", map[string]interface{}{
			"clientID":  clientID,
			"proxyName": proxyName,
		})
	default:
		if err := eg.Wait(); err != nil {
			p.logger.Debug("TCP data forwarding error", map[string]interface{}{
				"clientID":  clientID,
				"proxyName": proxyName,
				"error":     err.Error(),
			})
		}
	}

	p.logger.Debug("TCP data forwarding completed", map[string]interface{}{
		"clientID":  clientID,
		"proxyName": proxyName,
	})

	// 标记请求成功
	success = true
}

// acceptUDPConnections 接受UDP连接
func (p *proxyModule) acceptUDPConnections(conn net.PacketConn, clientID string, proxyName string) {
	buf := make([]byte, 65535) // UDP最大包大小

	for {
		n, remoteAddr, err := conn.ReadFrom(buf)
		if err != nil {
			// 检查是否是正常关闭
			select {
			case <-p.ctx.Done():
				return
			default:
				p.logger.Error("failed to read UDP packet", err, map[string]interface{}{
					"clientID":  clientID,
					"proxyName": proxyName,
				})
				return
			}
		}

		// 速率限制检查
		if !p.rateLimiter.Allow() {
			p.logger.Debug("UDP request rate limited", map[string]interface{}{
				"clientID":  clientID,
				"proxyName": proxyName,
			})
			continue
		}

		// 获取客户端的yamux会话
		session := p.data.GetYamuxSession(clientID)
		if session == nil {
			p.logger.Error("client yamux session not found", nil, map[string]interface{}{
				"clientID": clientID,
			})
			continue
		}

		// 打开一个新的yamux流
		stream, err := session.Open()
		if err != nil {
			p.logger.Error("failed to open yamux stream", err, map[string]interface{}{
				"clientID": clientID,
			})
			continue
		}

		// 发送UDP标识和目标信息
		if _, err := fmt.Fprintf(stream, "udp|%s\n", proxyName); err != nil {
			p.logger.Error("failed to send UDP proxy info", err, map[string]interface{}{
				"clientID":  clientID,
				"proxyName": proxyName,
			})
			stream.Close()
			continue
		}

		// 发送原始数据包
		if _, err := stream.Write(buf[:n]); err != nil {
			p.logger.Error("failed to send UDP data", err, map[string]interface{}{
				"clientID":  clientID,
				"proxyName": proxyName,
			})
			stream.Close()
			continue
		}

		// 异步处理响应
		go p.handleUDPResponse(stream, conn, remoteAddr, clientID, proxyName)
	}
}

// handleUDPResponse 处理UDP响应
func (p *proxyModule) handleUDPResponse(stream net.Conn, conn net.PacketConn, remoteAddr net.Addr, clientID string, proxyName string) {
	defer stream.Close()

	buf := make([]byte, 65535)
	n, err := stream.Read(buf)
	if err != nil {
		// 正常关闭不记录错误
		if err != io.EOF {
			p.logger.Debug("failed to read UDP response", map[string]interface{}{
				"error":     err.Error(),
				"clientID":  clientID,
				"proxyName": proxyName,
			})
		}
		return
	}

	// 发送响应回原始请求者
	if _, err := conn.WriteTo(buf[:n], remoteAddr); err != nil {
		p.logger.Error("failed to send UDP response", err, map[string]interface{}{
			"clientID":  clientID,
			"proxyName": proxyName,
		})
	}
}

// getSOCKSErrorCodeDesc 获取SOCKS5响应码的描述
func getSOCKSErrorCodeDesc(code byte) string {
	switch code {
	case 0x00:
		return "succeeded"
	case 0x01:
		return "general SOCKS server failure"
	case 0x02:
		return "connection not allowed by ruleset"
	case 0x03:
		return "network unreachable"
	case 0x04:
		return "host unreachable"
	case 0x05:
		return "connection refused"
	case 0x06:
		return "TTL expired"
	case 0x07:
		return "command not supported"
	case 0x08:
		return "address type not supported"
	default:
		return "unknown error"
	}
}
