package conf

import "fmt"

// ClientConfig 客户端配置
type ClientConfig struct {
	BaseConfig
	ServerControlAddr string          `json:"server_control_addr" yaml:"server_control_addr" ini:"server_control_addr" toml:"server_control_addr"`
	ServerDataAddr    string          `json:"server_data_addr" yaml:"server_data_addr" ini:"server_data_addr" toml:"server_data_addr"`
	Yamux             YamuxConfig     `json:"yamux" yaml:"yamux" ini:"yamux" toml:"yamux"`
	AuthToken         string          `json:"auth_token" yaml:"auth_token" ini:"auth_token" toml:"auth_token"`
	ClientID          string          `json:"client_id" yaml:"client_id" ini:"client_id" toml:"client_id"`
	HeartbeatInterval int64           `json:"heartbeat_interval" yaml:"heartbeat_interval" ini:"heartbeat_interval" toml:"heartbeat_interval"`
	ReconnectMin      int64           `json:"reconnect_min" yaml:"reconnect_min" ini:"reconnect_min" toml:"reconnect_min"`
	ReconnectMax      int64           `json:"reconnect_max" yaml:"reconnect_max" ini:"reconnect_max" toml:"reconnect_max"`
	Dial              DialConfig      `json:"dial" yaml:"dial" ini:"dial" toml:"dial"`
	TLS               TLSConfig       `json:"tls" yaml:"tls" ini:"tls" toml:"tls"`
	Proxies           []ProxyConfig   `json:"proxies" yaml:"proxies" ini:"proxies" toml:"proxies"`
	P2P               P2PConfig       `json:"p2p" yaml:"p2p" ini:"p2p" toml:"p2p"`
	RateLimit         RateLimitConfig `json:"rate_limit" yaml:"rate_limit" ini:"rate_limit" toml:"rate_limit"`
}

// DialConfig 网络连接配置
type DialConfig struct {
	Timeout          int64    `json:"timeout" yaml:"timeout" ini:"timeout" toml:"timeout"`
	KeepAlive        int64    `json:"keep_alive" yaml:"keep_alive" ini:"keep_alive" toml:"keep_alive"`
	FallbackDelay    int64    `json:"fallback_delay" yaml:"fallback_delay" ini:"fallback_delay" toml:"fallback_delay"`
	FailureThreshold int      `json:"failure_threshold" yaml:"failure_threshold" ini:"failure_threshold" toml:"failure_threshold"`
	CoolDown         int64    `json:"cool_down" yaml:"cool_down" ini:"cool_down" toml:"cool_down"`
	DNSStrategy      string   `json:"dns_strategy" yaml:"dns_strategy" ini:"dns_strategy" toml:"dns_strategy"`
	DNSServers       []string `json:"dns_servers" yaml:"dns_servers" ini:"dns_servers" toml:"dns_servers"`
	DNSTimeout       int64    `json:"dns_timeout" yaml:"dns_timeout" ini:"dns_timeout" toml:"dns_timeout"`
}

// ProxyConfig 代理配置
type ProxyConfig struct {
	Name        string     `json:"name" yaml:"name" ini:"name" toml:"name"`
	Type        string     `json:"type" yaml:"type" ini:"type" toml:"type"`
	RemoteAddr  string     `json:"remote_addr" yaml:"remote_addr" ini:"remote_addr" toml:"remote_addr"`
	LocalAddr   string     `json:"local_addr" yaml:"local_addr" ini:"local_addr" toml:"local_addr"`
	Auth        AuthConfig `json:"auth" yaml:"auth" ini:"auth" toml:"auth"`
	AllowCIDRs  []string   `json:"allow_cidrs" yaml:"allow_cidrs" ini:"allow_cidrs" toml:"allow_cidrs"`
	IdleTimeout int64      `json:"idle_timeout" yaml:"idle_timeout" ini:"idle_timeout" toml:"idle_timeout"`
}

// AuthConfig 认证配置
type AuthConfig struct {
	Username string `json:"username" yaml:"username" ini:"username" toml:"username"`
	Password string `json:"password" yaml:"password" ini:"password" toml:"password"`
}

// P2PConfig P2P配置
type P2PConfig struct {
	ListenAddr           string   `json:"listen_addr" yaml:"listen_addr" ini:"listen_addr" toml:"listen_addr"`
	STUNServers          []string `json:"stun_servers" yaml:"stun_servers" ini:"stun_servers" toml:"stun_servers"`
	EnableNAT            bool     `json:"enable_nat" yaml:"enable_nat" ini:"enable_nat" toml:"enable_nat"`
	ConnectTimeout       int64    `json:"connect_timeout" yaml:"connect_timeout" ini:"connect_timeout" toml:"connect_timeout"`
	HeartbeatInterval    int64    `json:"heartbeat_interval" yaml:"heartbeat_interval" ini:"heartbeat_interval" toml:"heartbeat_interval"`
	MaxReconnectAttempts int      `json:"max_reconnect_attempts" yaml:"max_reconnect_attempts" ini:"max_reconnect_attempts" toml:"max_reconnect_attempts"`
	ReconnectInterval    int64    `json:"reconnect_interval" yaml:"reconnect_interval" ini:"reconnect_interval" toml:"reconnect_interval"`
	EnableTLS            bool     `json:"enable_tls" yaml:"enable_tls" ini:"enable_tls" toml:"enable_tls"`
	CertFile             string   `json:"cert_file" yaml:"cert_file" ini:"cert_file" toml:"cert_file"`
	KeyFile              string   `json:"key_file" yaml:"key_file" ini:"key_file" toml:"key_file"`
}

// TURNConfig TURN服务器配置
type TURNConfig struct {
	ServerAddr string `json:"server_addr" yaml:"server_addr" ini:"server_addr" toml:"server_addr"`
	Username   string `json:"username" yaml:"username" ini:"username" toml:"username"`
	Password   string `json:"password" yaml:"password" ini:"password" toml:"password"`
}

// DefaultP2PConfig 默认P2P配置
func DefaultP2PConfig() P2PConfig {
	return P2PConfig{
		ListenAddr:           "", // 空表示自动选择端口
		STUNServers:          []string{"stun.l.google.com:19302", "stun.cloudflare.com:3478"},
		EnableNAT:            true,
		ConnectTimeout:       30000000000,
		HeartbeatInterval:    30000000000,
		MaxReconnectAttempts: 5,
		ReconnectInterval:    5000000000,
		EnableTLS:            false,
	}
}

// DefaultClientConfig 默认客户端配置
func DefaultClientConfig() ClientConfig {
	return ClientConfig{
		BaseConfig:        DefaultBaseConfig(),
		HeartbeatInterval: 15000000000,
		ReconnectMin:      1000000000,
		ReconnectMax:      30000000000,
		Dial: DialConfig{
			Timeout:          8000000000,
			KeepAlive:        30000000000,
			FallbackDelay:    300000000,
			FailureThreshold: 5,
			CoolDown:         30000000000,
			DNSStrategy:      "system",
			DNSServers:       []string{"1.1.1.1:53", "8.8.8.8:53"},
			DNSTimeout:       2000000000,
		},
		P2P: DefaultP2PConfig(),
		RateLimit: RateLimitConfig{
			RequestsPerSecond: 100, // 默认每秒100请求
			Burst:             200, // 默认突发200
		},
	}
}

// Validate 验证配置
func (c *ClientConfig) Validate() error {
	if c.ServerControlAddr == "" {
		return fmt.Errorf("server_control_addr is required")
	}
	if c.ServerDataAddr == "" {
		return fmt.Errorf("server_data_addr is required")
	}
	if c.AuthToken == "" {
		return fmt.Errorf("auth_token is required")
	}
	if c.ClientID == "" {
		return fmt.Errorf("client_id is required")
	}
	return nil
}
