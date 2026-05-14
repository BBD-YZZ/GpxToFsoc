package proxy

import (
	"gpxtofsoc/internal/client/logger"
	"gpxtofsoc/pkg/conf"
)

// UDPProxy UDP代理实现
type UDPProxy struct {
	config     conf.ProxyConfig
	logger     logger.Logger
	controller Controller
}

// NewUDPProxy 创建UDP代理实例
func NewUDPProxy(config conf.ProxyConfig, logger logger.Logger, controller Controller) (Proxy, error) {
	return &UDPProxy{
		config:     config,
		logger:     logger,
		controller: controller,
	}, nil
}

// Start 启动UDP代理
func (p *UDPProxy) Start() error {
	p.logger.Info("Starting UDP proxy", map[string]interface{}{
		"name":        p.config.Name,
		"remote_addr": p.config.RemoteAddr,
		"local_addr":  p.config.LocalAddr,
	})
	return nil
}

// Stop 停止UDP代理
func (p *UDPProxy) Stop() error {
	p.logger.Info("Stopping UDP proxy", map[string]interface{}{
		"name": p.config.Name,
	})
	return nil
}

// Name 获取代理名称
func (p *UDPProxy) Name() string {
	return p.config.Name
}

// Type 获取代理类型
func (p *UDPProxy) Type() string {
	return "udp"
}
