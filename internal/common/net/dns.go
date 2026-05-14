package net

import (
	"context"
	"net"
	"time"
)

// DefaultDNSResolver 默认DNS解析器
type DefaultDNSResolver struct {
	config *NetworkConfig
	resolver *net.Resolver
}

// NewDefaultDNSResolver 创建默认DNS解析器
func NewDefaultDNSResolver(config *NetworkConfig) *DefaultDNSResolver {
	if config == nil {
		config = DefaultNetworkConfig()
	}

	var resolver *net.Resolver
	if config.DNSStrategy == "custom" && len(config.DNSServers) > 0 {
		// 使用自定义DNS服务器
		resolver = &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				d := &net.Dialer{Timeout: config.DNSTimeout}
				// 轮询使用配置的DNS服务器
				for _, server := range config.DNSServers {
					conn, err := d.DialContext(ctx, network, server)
					if err == nil {
						return conn, nil
					}
				}
				// 如果所有DNS服务器都失败，使用默认DNS
				return d.DialContext(ctx, network, "1.1.1.1:53")
			},
		}
	} else {
		// 使用系统默认DNS
		resolver = net.DefaultResolver
	}

	return &DefaultDNSResolver{
		config:    config,
		resolver:  resolver,
	}
}

// Resolve 解析域名
func (r *DefaultDNSResolver) Resolve(host string) ([]net.IP, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.config.DNSTimeout)
	defer cancel()
	return r.ResolveContext(ctx, host)
}

// ResolveContext 带上下文的域名解析
func (r *DefaultDNSResolver) ResolveContext(ctx context.Context, host string) ([]net.IP, error) {
	addrs, err := r.resolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}

	ips := make([]net.IP, len(addrs))
	for i, addr := range addrs {
		ips[i] = addr.IP
	}

	return ips, nil
}

// SetTimeout 设置解析超时
func (r *DefaultDNSResolver) SetTimeout(timeout time.Duration) {
	r.config.DNSTimeout = timeout
}

// GetTimeout 获取解析超时
func (r *DefaultDNSResolver) GetTimeout() time.Duration {
	return r.config.DNSTimeout
}
