package net

import (
	"context"
	"net"
	"time"
)

// Dialer 网络连接管理器接口
type Dialer interface {
	// Dial 建立网络连接
	Dial(network, address string) (net.Conn, error)
	// DialContext 带上下文的网络连接
	DialContext(ctx context.Context, network, address string) (net.Conn, error)
	// SetTimeout 设置连接超时
	SetTimeout(timeout time.Duration)
	// GetTimeout 获取连接超时
	GetTimeout() time.Duration
}

// Listener 网络监听器接口
type Listener interface {
	// Accept 接受连接
	Accept() (net.Conn, error)
	// Close 关闭监听器
	Close() error
	// Addr 获取监听地址
	Addr() net.Addr
}

// Connection 网络连接接口
type Connection interface {
	// Read 读取数据
	Read(b []byte) (n int, err error)
	// Write 写入数据
	Write(b []byte) (n int, err error)
	// Close 关闭连接
	Close() error
	// LocalAddr 获取本地地址
	LocalAddr() net.Addr
	// RemoteAddr 获取远程地址
	RemoteAddr() net.Addr
	// SetDeadline 设置超时时间
	SetDeadline(t time.Time) error
	// SetReadDeadline 设置读取超时时间
	SetReadDeadline(t time.Time) error
	// SetWriteDeadline 设置写入超时时间
	SetWriteDeadline(t time.Time) error
}

// DNSResolver DNS解析器接口
type DNSResolver interface {
	// Resolve 解析域名
	Resolve(host string) ([]net.IP, error)
	// ResolveContext 带上下文的域名解析
	ResolveContext(ctx context.Context, host string) ([]net.IP, error)
	// SetTimeout 设置解析超时
	SetTimeout(timeout time.Duration)
	// GetTimeout 获取解析超时
	GetTimeout() time.Duration
}

// Heartbeat 心跳检测接口
type Heartbeat interface {
	// Start 启动心跳检测
	Start(ctx context.Context, conn net.Conn)
	// Stop 停止心跳检测
	Stop()
	// IsAlive 检查连接是否活跃
	IsAlive() bool
}

// NetworkConfig 网络配置
type NetworkConfig struct {
	// 连接超时
	Timeout time.Duration
	// 保持连接时间
	KeepAlive time.Duration
	// 回退延迟
	FallbackDelay time.Duration
	// 失败阈值
	FailureThreshold int
	// 冷却时间
	CoolDown time.Duration
	// DNS策略
	DNSStrategy string
	// DNS服务器
	DNSServers []string
	// DNS超时
	DNSTimeout time.Duration
}

// DefaultNetworkConfig 默认网络配置
func DefaultNetworkConfig() *NetworkConfig {
	return &NetworkConfig{
		Timeout:          8 * time.Second,
		KeepAlive:        30 * time.Second,
		FallbackDelay:    300 * time.Millisecond,
		FailureThreshold: 5,
		CoolDown:         30 * time.Second,
		DNSStrategy:      "system",
		DNSServers:       []string{"1.1.1.1:53", "8.8.8.8:53"},
		DNSTimeout:       2 * time.Second,
	}
}
