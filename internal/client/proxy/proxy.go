package proxy

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"

	"gpxtofsoc/internal/client/logger"
	"gpxtofsoc/internal/common/ratelimit"
	"gpxtofsoc/pkg/conf"

	"golang.org/x/time/rate"
)

// Proxy 代理接口
type Proxy interface {
	Start() error
	Stop() error
	Name() string
	Type() string
}

// ProxyManager 代理管理器
type ProxyManager struct {
	config      *conf.ClientConfig
	logger      logger.Logger
	controller  Controller
	proxies     map[string]Proxy
	ctx         context.Context
	cancel      context.CancelFunc
	mu          sync.RWMutex
	rateLimiter *ratelimit.RateLimiter
}

// Controller 控制模块接口
type Controller interface {
	GetConnection() (io.ReadWriteCloser, error)
	RegisterProxy(proxy conf.ProxyConfig) error
	UnregisterProxy(proxyID string) error
	SetStreamHandler(handler func(stream net.Conn))
	WaitForReady(timeout time.Duration) error
}

// NewProxyManager 创建代理管理器
func NewProxyManager(config *conf.ClientConfig, logger logger.Logger, controller Controller) *ProxyManager {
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

	return &ProxyManager{
		config:      config,
		logger:      logger,
		controller:  controller,
		proxies:     make(map[string]Proxy),
		ctx:         ctx,
		cancel:      cancel,
		rateLimiter: ratelimit.NewRateLimiter(rate.Limit(requestsPerSecond), burst),
	}
}

// Start 启动所有代理
func (pm *ProxyManager) Start() error {
	// pm.logger.Info("Starting proxy manager", map[string]interface{}{
	// 	"proxy_count": len(pm.config.Proxies),
	// })

	// 设置流处理器来处理服务端主动打开的流
	pm.controller.SetStreamHandler(pm.handleServerStream)

	for _, proxyConfig := range pm.config.Proxies {
		proxy, err := pm.createProxy(proxyConfig)
		if err != nil {
			pm.logger.Error("Failed to create proxy", err, map[string]interface{}{
				"proxy_name": proxyConfig.Name,
				"proxy_type": proxyConfig.Type,
			})
			continue
		}

		if err := proxy.Start(); err != nil {
			pm.logger.Error("Failed to start proxy", err, map[string]interface{}{
				"proxy_name": proxyConfig.Name,
				"proxy_type": proxyConfig.Type,
			})
			continue
		}

		pm.mu.Lock()
		pm.proxies[proxyConfig.Name] = proxy
		pm.mu.Unlock()

		// 注册代理到服务端
		if err := pm.controller.RegisterProxy(proxyConfig); err != nil {
			pm.logger.Error("Failed to register proxy to server", err, map[string]interface{}{
				"proxy_name": proxyConfig.Name,
				"proxy_type": proxyConfig.Type,
			})
		}
	}

	return nil
}

// Stop 停止所有代理
func (pm *ProxyManager) Stop() error {
	// pm.logger.Info("Stopping proxy manager", nil)
	pm.cancel()

	pm.mu.RLock()
	proxies := make([]Proxy, 0, len(pm.proxies))
	for _, proxy := range pm.proxies {
		proxies = append(proxies, proxy)
	}
	pm.mu.RUnlock()

	for _, proxy := range proxies {
		if err := proxy.Stop(); err != nil {
			pm.logger.Error("Failed to stop proxy", err, map[string]interface{}{
				"proxy_name": proxy.Name(),
				"proxy_type": proxy.Type(),
			})
		}

		// 注销代理（忽略关闭时的错误，因为连接可能已断开）
		if err := pm.controller.UnregisterProxy(proxy.Name()); err != nil {
			pm.logger.Debug("Failed to unregister proxy from server during shutdown", map[string]interface{}{
				"proxy_name": proxy.Name(),
				"proxy_type": proxy.Type(),
			})
		}
	}

	pm.mu.Lock()
	pm.proxies = make(map[string]Proxy)
	pm.mu.Unlock()

	return nil
}

// createProxy 创建代理实例
func (pm *ProxyManager) createProxy(config conf.ProxyConfig) (Proxy, error) {
	switch config.Type {
	case "tcp":
		return NewTCPProxy(config, pm.logger, pm.controller)
	case "udp":
		return NewUDPProxy(config, pm.logger, pm.controller)
	case "socks5":
		return NewSOCKS5Proxy(config, pm.logger, pm.controller)
	case "http":
		return NewHTTPProxy(config, pm.logger, pm.controller)
	default:
		return nil, fmt.Errorf("unsupported proxy type: %s", config.Type)
	}
}

// GetProxy 获取代理实例
func (pm *ProxyManager) GetProxy(name string) (Proxy, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	proxy, ok := pm.proxies[name]
	if !ok {
		return nil, fmt.Errorf("proxy not found: %s", name)
	}

	return proxy, nil
}

// ListProxies 列出所有代理
func (pm *ProxyManager) ListProxies() []Proxy {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	proxies := make([]Proxy, 0, len(pm.proxies))
	for _, proxy := range pm.proxies {
		proxies = append(proxies, proxy)
	}

	return proxies
}

// handleTCPStream 处理TCP端口转发流
func (pm *ProxyManager) handleTCPStream(stream net.Conn, proxyName string) {
	pm.logger.Debug("Received TCP proxy request from server", map[string]interface{}{
		"proxy_name": proxyName,
	})

	// 获取对应的TCP代理
	pm.mu.RLock()
	proxy, ok := pm.proxies[proxyName]
	pm.mu.RUnlock()

	if !ok {
		pm.logger.Error("TCP proxy not found", nil, map[string]interface{}{
			"proxy_name": proxyName,
		})
		return
	}

	// 获取TCP代理的本地监听地址
	tcpProxy, ok := proxy.(*TCPProxy)
	if !ok {
		pm.logger.Error("Proxy is not a TCP proxy", nil, map[string]interface{}{
			"proxy_name": proxyName,
		})
		return
	}

	// 连接到本地监听地址（设置30秒超时）
	dialer := &net.Dialer{
		Timeout: 30 * time.Second,
	}
	localConn, err := dialer.Dial("tcp", tcpProxy.config.LocalAddr)
	if err != nil {
		pm.logger.Error("Failed to connect to local TCP proxy", err, map[string]interface{}{
			"proxy_name": proxyName,
			"local_addr": tcpProxy.config.LocalAddr,
		})
		return
	}
	defer localConn.Close()

	pm.logger.Debug("Connected to local service, starting TCP port forwarding", map[string]interface{}{
		"proxy_name": proxyName,
		"local_addr": tcpProxy.config.LocalAddr,
	})

	// 使用4KB缓冲区降低延迟（适合交互式协议如RDP）
	buf1 := make([]byte, 4*1024)
	buf2 := make([]byte, 4*1024)

	// 双向数据转发
	done := make(chan struct{}, 2)

	// 服务端到本地
	go func() {
		io.CopyBuffer(localConn, stream, buf1)
		done <- struct{}{}
	}()

	// 本地到服务端
	go func() {
		io.CopyBuffer(stream, localConn, buf2)
		done <- struct{}{}
	}()

	// 等待两个方向都完成
	<-done
	<-done

	pm.logger.Debug("TCP port forwarding completed", map[string]interface{}{
		"proxy_name": proxyName,
	})
}

// handleUDPStream 处理UDP端口转发流
// stream 由调用者负责关闭
func (pm *ProxyManager) handleUDPStream(stream net.Conn, proxyName string) {
	pm.logger.Debug("Received UDP proxy request from server", map[string]interface{}{
		"proxy_name": proxyName,
	})

	// 获取对应的UDP代理
	pm.mu.RLock()
	proxy, ok := pm.proxies[proxyName]
	pm.mu.RUnlock()

	if !ok {
		pm.logger.Error("UDP proxy not found", nil, map[string]interface{}{
			"proxy_name": proxyName,
		})
		return
	}

	// 获取UDP代理的本地地址
	udpProxy, ok := proxy.(*UDPProxy)
	if !ok {
		pm.logger.Error("Proxy is not a UDP proxy", nil, map[string]interface{}{
			"proxy_name": proxyName,
		})
		return
	}

	// 读取服务端发来的UDP数据
	buf := make([]byte, 65535)
	n, err := stream.Read(buf)
	if err != nil {
		pm.logger.Error("Failed to read UDP data from server", err, map[string]interface{}{
			"proxy_name": proxyName,
		})
		return
	}

	// 创建UDP连接到本地服务
	localConn, err := net.Dial("udp", udpProxy.config.LocalAddr)
	if err != nil {
		pm.logger.Error("Failed to connect to local UDP proxy", err, map[string]interface{}{
			"proxy_name": proxyName,
			"local_addr": udpProxy.config.LocalAddr,
		})
		return
	}
	defer localConn.Close()

	// 发送数据到本地服务
	if _, err := localConn.Write(buf[:n]); err != nil {
		pm.logger.Error("Failed to send UDP data to local service", err, map[string]interface{}{
			"proxy_name": proxyName,
		})
		return
	}

	// 读取响应
	responseBuf := make([]byte, 65535)
	n, err = localConn.Read(responseBuf)
	if err != nil {
		pm.logger.Error("Failed to read UDP response from local service", err, map[string]interface{}{
			"proxy_name": proxyName,
		})
		return
	}

	// 发送响应回服务端
	if _, err := stream.Write(responseBuf[:n]); err != nil {
		pm.logger.Error("Failed to send UDP response to server", err, map[string]interface{}{
			"proxy_name": proxyName,
		})
	}

	pm.logger.Debug("UDP port forwarding completed", map[string]interface{}{
		"proxy_name": proxyName,
	})
}

// handleServerStream 处理服务端主动打开的流
func (pm *ProxyManager) handleServerStream(stream net.Conn) {
	defer stream.Close()

	// 从服务端读取目标地址
	// 格式1：tcp|proxyName\n - TCP端口转发
	// 格式2：proxyName|targetAddr\n - SOCKS5/HTTP代理
	reader := bufio.NewReader(stream)
	line, err := reader.ReadString('\n')
	if err != nil {
		// EOF 是正常的连接关闭，只记录 Debug 级别
		if err == io.EOF {
			pm.logger.Debug("Failed to read target address from server", nil)
		} else {
			pm.logger.Error("Failed to read target address from server", err, nil)
		}
		return
	}

	line = strings.TrimSpace(line)
	parts := strings.SplitN(line, "|", 2)
	if len(parts) != 2 {
		pm.logger.Error("Invalid target address format", nil, map[string]interface{}{
			"received": line,
		})
		return
	}

	// 速率限制检查
	if !pm.rateLimiter.Allow() {
		pm.logger.Debug("Request rate limited", map[string]interface{}{
			"proxy_name": parts[1],
		})
		return
	}

	// 判断是TCP/UDP端口转发还是SOCKS5/HTTP代理
	switch parts[0] {
	case "tcp":
		// TCP端口转发：异步处理，避免阻塞主协程
		proxyName := parts[1]
		pm.handleTCPStream(stream, proxyName)
		return
	case "udp":
		// UDP端口转发：处理UDP数据包（同步处理）
		proxyName := parts[1]
		pm.handleUDPStream(stream, proxyName)
		return
	}

	// SOCKS5/HTTP代理
	proxyName := parts[0]
	targetAddr := parts[1]

	pm.logger.Debug("Received proxy request from server", map[string]interface{}{
		"proxy_name":  proxyName,
		"target_addr": targetAddr,
	})

	// 获取对应的代理并处理
	pm.mu.RLock()
	proxy, ok := pm.proxies[proxyName]
	pm.mu.RUnlock()

	if !ok {
		pm.logger.Error("Proxy not found", nil, map[string]interface{}{
			"proxy_name": proxyName,
		})
		return
	}

	// 根据代理类型处理
	switch p := proxy.(type) {
	case *SOCKS5Proxy:
		p.HandleConnection(stream, targetAddr)
	case *HTTPProxy:
		p.HandleConnection(stream, targetAddr)
	default:
		pm.logger.Error("Unsupported proxy type for server stream", nil, map[string]interface{}{
			"proxy_name": proxyName,
			"proxy_type": proxy.Type(),
		})
	}
}
