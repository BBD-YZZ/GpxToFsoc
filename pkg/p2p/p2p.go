package p2p

import (
	"context"
	"net"
	"time"
)

// P2P P2P接口
type P2P interface {
	// Start 启动P2P
	Start(ctx context.Context) error
	// Stop 停止P2P
	Stop(ctx context.Context) error
	// Connect 连接到对等节点
	Connect(peerID string, addr string) (Conn, error)
	// Accept 接受连接
	Accept() (Conn, error)
	// GetPeerID 获取对等节点ID
	GetPeerID() string
	// GetAddr 获取监听地址
	GetAddr() net.Addr
}

// Conn P2P连接接口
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
	// GetPeerID 获取对等节点ID
	GetPeerID() string
}

// Config P2P配置
type Config struct {
	// 监听地址
	ListenAddr string
	// STUN服务器地址
	STUNServers []string
	// TURN服务器配置
	TURNConfig *TURNConfig
	// 连接超时
	ConnectTimeout time.Duration
	// 心跳间隔
	HeartbeatInterval time.Duration
	// 最大重连次数
	MaxReconnectAttempts int
	// 重连间隔
	ReconnectInterval time.Duration
	// 是否启用NAT穿透
	EnableNAT bool
	// 是否启用TLS
	EnableTLS bool
	// 证书文件路径
	CertFile string
	// 密钥文件路径
	KeyFile string
}

// TURNConfig TURN服务器配置
type TURNConfig struct {
	// TURN服务器地址
	ServerAddr string
	// 用户名
	Username string
	// 密码
	Password string
}

// NATType NAT类型
type NATType string

const (
	// NATTypeUnknown 未知NAT类型
	NATTypeUnknown NATType = "unknown"
	// NATTypeNone 无NAT
	NATTypeNone NATType = "none"
	// NATTypeFullCone 全锥形NAT
	NATTypeFullCone NATType = "full_cone"
	// NATTypeRestrictedCone 限制锥形NAT
	NATTypeRestrictedCone NATType = "restricted_cone"
	// NATTypePortRestrictedCone 端口限制锥形NAT
	NATTypePortRestrictedCone NATType = "port_restricted_cone"
	// NATTypeSymmetric 对称NAT
	NATTypeSymmetric NATType = "symmetric"
)

// PeerInfo 对等节点信息
type PeerInfo struct {
	// 对等节点ID
	PeerID string
	// 公网地址
	PublicAddr net.Addr
	// 内网地址
	PrivateAddr net.Addr
	// NAT类型
	NATType NATType
}

// DefaultConfig 默认P2P配置
func DefaultConfig() *Config {
	return &Config{
		ListenAddr:           ":0",
		STUNServers:          []string{"stun.l.google.com:19302", "stun1.l.google.com:19302", "stun2.l.google.com:19302"},
		ConnectTimeout:       30 * time.Second,
		HeartbeatInterval:    30 * time.Second,
		MaxReconnectAttempts: 10,
		ReconnectInterval:    5 * time.Second,
		EnableNAT:            true,
		EnableTLS:            false,
	}
}
