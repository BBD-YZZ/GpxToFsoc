package proxy

import (
	"bufio"
	"context"
	"io"
	"net"
	"strings"
	"time"

	"gpxtofsoc/internal/client/logger"
	"gpxtofsoc/pkg/conf"
)

// HTTPProxy HTTP代理实现
type HTTPProxy struct {
	config     conf.ProxyConfig
	logger     logger.Logger
	controller Controller
	ctx        context.Context
	cancel     context.CancelFunc
}

// NewHTTPProxy 创建HTTP代理实例
func NewHTTPProxy(config conf.ProxyConfig, logger logger.Logger, controller Controller) (Proxy, error) {
	ctx, cancel := context.WithCancel(context.Background())
	return &HTTPProxy{
		config:     config,
		logger:     logger,
		controller: controller,
		ctx:        ctx,
		cancel:     cancel,
	}, nil
}

// Start 启动HTTP代理
func (p *HTTPProxy) Start() error {
	p.logger.Info("Starting HTTP proxy (waiting for connections from server)", map[string]interface{}{
		"name":        p.config.Name,
		"remote_addr": p.config.RemoteAddr,
	})

	go p.waitForConnection()

	return nil
}

// Stop 停止HTTP代理
func (p *HTTPProxy) Stop() error {
	p.logger.Info("Stopping HTTP proxy", map[string]interface{}{
		"name": p.config.Name,
	})

	p.cancel()

	return nil
}

// Name 获取代理名称
func (p *HTTPProxy) Name() string {
	return p.config.Name
}

// Type 获取代理类型
func (p *HTTPProxy) Type() string {
	return "http"
}

// waitForConnection 等待服务端的连接请求
func (p *HTTPProxy) waitForConnection() {
	for {
		select {
		case <-p.ctx.Done():
			return
		default:
			p.handleHTTPRequest()
			time.Sleep(100 * time.Millisecond)
		}
	}
}

// handleHTTPRequest 处理HTTP请求
func (p *HTTPProxy) handleHTTPRequest() {
	// 获取与服务端的连接
	conn, err := p.controller.GetConnection()
	if err != nil {
		p.logger.Error("Failed to get server connection", err, nil)
		return
	}
	defer conn.Close()

	p.logger.Debug("Received HTTP request from server", map[string]interface{}{
		"proxy_name": p.config.Name,
	})

	// 读取目标地址
	reader := bufio.NewReader(conn)
	targetAddr, err := reader.ReadString('\n')
	if err != nil {
		// EOF 是正常的连接关闭，只记录 Debug 级别
		if err == io.EOF {
			p.logger.Debug("Failed to read target address", nil)
		} else {
			p.logger.Error("Failed to read target address", err, nil)
		}
		return
	}
	targetAddr = strings.TrimSpace(targetAddr)

	p.logger.Debug("Connecting to target", map[string]interface{}{
		"proxy_name": p.config.Name,
		"target":     targetAddr,
	})

	// 连接到目标服务器
	targetConn, err := net.Dial("tcp", targetAddr)
	if err != nil {
		p.logger.Debug("Failed to connect to target", map[string]interface{}{
			"target": targetAddr,
			"error":  err.Error(),
		})
		conn.Write([]byte("HTTP/1.1 502 Bad Gateway\r\n\r\n"))
		return
	}
	defer targetConn.Close()

	// 发送成功响应
	conn.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))

	p.logger.Debug("Starting data forwarding", map[string]interface{}{
		"proxy_name": p.config.Name,
		"target":     targetAddr,
	})

	// 双向数据转发
	done := make(chan struct{})

	// 服务端到目标服务器
	go func() {
		defer close(done)
		_, err := io.Copy(targetConn, conn)
		if err != nil {
			p.logger.Debug("Server to target copy error", map[string]interface{}{
				"proxy_name": p.config.Name,
				"error":      err.Error(),
			})
		}
	}()

	// 目标服务器到服务端
	go func() {
		_, err := io.Copy(conn, targetConn)
		if err != nil {
			p.logger.Debug("Target to server copy error", map[string]interface{}{
				"proxy_name": p.config.Name,
				"error":      err.Error(),
			})
		}
		<-done
	}()

	<-done

	p.logger.Debug("HTTP data forwarding completed", map[string]interface{}{
		"proxy_name": p.config.Name,
		"target":     targetAddr,
	})
}

// HandleConnection 处理来自服务端的连接
func (p *HTTPProxy) HandleConnection(stream net.Conn, targetAddr string) {
	defer stream.Close()

	p.logger.Debug("Handling HTTP connection from server", map[string]interface{}{
		"proxy_name": p.config.Name,
		"target":     targetAddr,
	})

	// 连接到目标服务器
	targetConn, err := net.Dial("tcp", targetAddr)
	if err != nil {
		p.logger.Warn("Failed to connect to target", map[string]interface{}{
			"target": targetAddr,
		})
		stream.Write([]byte("HTTP/1.1 502 Bad Gateway\r\n\r\n"))
		return
	}
	defer targetConn.Close()

	// 发送成功响应给服务端
	stream.Write([]byte("HTTP/1.1 200 OK\n"))

	p.logger.Debug("Starting data forwarding", map[string]interface{}{
		"proxy_name": p.config.Name,
		"target":     targetAddr,
	})

	// 双向数据转发
	done := make(chan struct{})

	// 服务端到目标服务器
	go func() {
		defer close(done)
		_, err := io.Copy(targetConn, stream)
		if err != nil {
			p.logger.Debug("Server to target copy error", map[string]interface{}{
				"proxy_name": p.config.Name,
				"error":      err.Error(),
			})
		}
	}()

	// 目标服务器到服务端
	go func() {
		_, err := io.Copy(stream, targetConn)
		if err != nil {
			p.logger.Debug("Target to server copy error", map[string]interface{}{
				"proxy_name": p.config.Name,
				"error":      err.Error(),
			})
		}
		<-done
	}()

	<-done

	p.logger.Debug("HTTP data forwarding completed", map[string]interface{}{
		"proxy_name": p.config.Name,
		"target":     targetAddr,
	})
}
