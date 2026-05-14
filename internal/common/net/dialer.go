package net

import (
	"context"
	"net"
	"time"
)

// DefaultDialer 默认网络连接管理器
type DefaultDialer struct {
	config *NetworkConfig
	dialer *net.Dialer
}

// NewDefaultDialer 创建默认网络连接管理器
func NewDefaultDialer(config *NetworkConfig) *DefaultDialer {
	if config == nil {
		config = DefaultNetworkConfig()
	}

	dialer := &net.Dialer{
		Timeout:       config.Timeout,
		KeepAlive:     config.KeepAlive,
		FallbackDelay: config.FallbackDelay,
	}

	return &DefaultDialer{
		config: config,
		dialer: dialer,
	}
}

// Dial 建立网络连接
func (d *DefaultDialer) Dial(network, address string) (net.Conn, error) {
	return d.dialer.Dial(network, address)
}

// DialContext 带上下文的网络连接
func (d *DefaultDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	return d.dialer.DialContext(ctx, network, address)
}

// SetTimeout 设置连接超时
func (d *DefaultDialer) SetTimeout(timeout time.Duration) {
	d.config.Timeout = timeout
	d.dialer.Timeout = timeout
}

// GetTimeout 获取连接超时
func (d *DefaultDialer) GetTimeout() time.Duration {
	return d.config.Timeout
}
