package transport

import (
	"net"
	"time"
)

// Transport 传输层接口
type Transport interface {
	// Dial 建立连接
	Dial(addr string) (Conn, error)
	// Listen 监听连接
	Listen(addr string) (Listener, error)
	// Close 关闭传输层
	Close() error
}

// Conn 连接接口
type Conn interface {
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

// Listener 监听器接口
type Listener interface {
	// Accept 接受连接
	Accept() (Conn, error)
	// Close 关闭监听器
	Close() error
	// Addr 获取监听地址
	Addr() net.Addr
}

// Config 传输层配置
type Config struct {
	// TLS配置
	TLS *TLSConfig
	// 连接超时
	DialTimeout time.Duration
	// 写入超时
	WriteTimeout time.Duration
	// 读取超时
	ReadTimeout time.Duration
	// 心跳间隔
	HeartbeatInterval time.Duration
	// 重连间隔
	ReconnectInterval time.Duration
	// 最大重连次数
	MaxReconnectAttempts int
}

// TLSConfig TLS配置
type TLSConfig struct {
	// 是否启用TLS
	Enable bool
	// 证书文件路径
	CertFile string
	// 密钥文件路径
	KeyFile string
	// 是否跳过证书验证
	InsecureSkipVerify bool
}

// DefaultConfig 默认传输层配置
func DefaultConfig() *Config {
	return &Config{
		TLS: &TLSConfig{
			Enable: true,
		},
		DialTimeout:         10 * time.Second,
		WriteTimeout:        10 * time.Second,
		ReadTimeout:         10 * time.Second,
		HeartbeatInterval:   30 * time.Second,
		ReconnectInterval:   5 * time.Second,
		MaxReconnectAttempts: 10,
	}
}
