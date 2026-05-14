package proxy

import (
	"gpxtofsoc/internal/client/logger"
	"gpxtofsoc/pkg/conf"
)

// TCPProxy TCP代理实现（仅用于存储配置，实际转发由handleTCPStream处理）
type TCPProxy struct {
	config     conf.ProxyConfig
	logger     logger.Logger
	controller Controller
}

// NewTCPProxy 创建TCP代理实例
func NewTCPProxy(config conf.ProxyConfig, logger logger.Logger, controller Controller) (Proxy, error) {
	return &TCPProxy{
		config:     config,
		logger:     logger,
		controller: controller,
	}, nil
}

// Start 启动TCP代理（TCP端口转发不需要客户端监听端口）
func (p *TCPProxy) Start() error {
	p.logger.Info("Starting TCP proxy", map[string]interface{}{
		"name":        p.config.Name,
		"local_addr":  p.config.LocalAddr,
		"remote_addr": p.config.RemoteAddr,
	})
	return nil
}

// Stop 停止TCP代理
func (p *TCPProxy) Stop() error {
	p.logger.Info("Stopping TCP proxy", map[string]interface{}{
		"name": p.config.Name,
	})
	return nil
}

// Name 获取代理名称
func (p *TCPProxy) Name() string {
	return p.config.Name
}

// Type 获取代理类型
func (p *TCPProxy) Type() string {
	return "tcp"
}
