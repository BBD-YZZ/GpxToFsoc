package conf

import "fmt"

// ServerConfig 服务端配置
type ServerConfig struct {
	BaseConfig
	ControlBindAddr string          `json:"control_bind_addr" yaml:"control_bind_addr" ini:"control_bind_addr" toml:"control_bind_addr"`
	DataBindAddr    string          `json:"data_bind_addr" yaml:"data_bind_addr" ini:"data_bind_addr" toml:"data_bind_addr"`
	MetricsBindAddr string          `json:"metrics_bind_addr" yaml:"metrics_bind_addr" ini:"metrics_bind_addr" toml:"metrics_bind_addr"`
	MetricsAuth     MetricsAuth     `json:"metrics_auth" yaml:"metrics_auth" ini:"metrics_auth" toml:"metrics_auth"`
	Yamux           YamuxConfig     `json:"yamux" yaml:"yamux" ini:"yamux" toml:"yamux"`
	AuthToken       string          `json:"auth_token" yaml:"auth_token" ini:"auth_token" toml:"auth_token"`
	HeartbeatTTL    int64           `json:"heartbeat_ttl" yaml:"heartbeat_ttl" ini:"heartbeat_ttl" toml:"heartbeat_ttl"`
	TLS             TLSConfig       `json:"tls" yaml:"tls" ini:"tls" toml:"tls"`
	RateLimit       RateLimitConfig `json:"rate_limit" yaml:"rate_limit" ini:"rate_limit" toml:"rate_limit"`
	Alert           AlertConfig     `json:"alert" yaml:"alert" ini:"alert" toml:"alert"`
}

// RateLimitConfig 速率限制配置
type RateLimitConfig struct {
	RequestsPerSecond float64 `json:"requests_per_second" yaml:"requests_per_second" ini:"requests_per_second" toml:"requests_per_second"`
	Burst             int     `json:"burst" yaml:"burst" ini:"burst" toml:"burst"`
}

// MetricsAuth 监控认证信息
type MetricsAuth struct {
	Username string `json:"username" yaml:"username" ini:"username" toml:"username"`
	Password string `json:"password" yaml:"password" ini:"password" toml:"password"`
}

// YamuxConfig Yamux协议配置
type YamuxConfig struct {
	KeepaliveInterval      int64 `json:"keepalive_interval" yaml:"keepalive_interval" ini:"keepalive_interval" toml:"keepalive_interval"`
	ConnectionWriteTimeout int64 `json:"connection_write_timeout" yaml:"connection_write_timeout" ini:"connection_write_timeout" toml:"connection_write_timeout"`
	StreamCloseTimeout     int64 `json:"stream_close_timeout" yaml:"stream_close_timeout" ini:"stream_close_timeout" toml:"stream_close_timeout"`
}

// AlertConfig 告警配置
type AlertConfig struct {
	Enabled  bool             `json:"enabled" yaml:"enabled" ini:"enabled" toml:"enabled"`
	Email    EmailNotifier    `json:"email" yaml:"email" ini:"email" toml:"email"`
	DingTalk DingTalkNotifier `json:"dingtalk" yaml:"dingtalk" ini:"dingtalk" toml:"dingtalk"`
	Webhook  WebhookNotifier  `json:"webhook" yaml:"webhook" ini:"webhook" toml:"webhook"`
	Rules    []AlertRule      `json:"rules" yaml:"rules" ini:"rules" toml:"rules"`
}

// EmailNotifier 邮件通知器配置
type EmailNotifier struct {
	Enabled  bool     `json:"enabled" yaml:"enabled" ini:"enabled" toml:"enabled"`
	SMTPHost string   `json:"smtp_host" yaml:"smtp_host" ini:"smtp_host" toml:"smtp_host"`
	SMTPPort int      `json:"smtp_port" yaml:"smtp_port" ini:"smtp_port" toml:"smtp_port"`
	Username string   `json:"username" yaml:"username" ini:"username" toml:"username"`
	Password string   `json:"password" yaml:"password" ini:"password" toml:"password"`
	From     string   `json:"from" yaml:"from" ini:"from" toml:"from"`
	To       []string `json:"to" yaml:"to" ini:"to" toml:"to"`
}

// DingTalkNotifier 钉钉通知器配置
type DingTalkNotifier struct {
	Enabled    bool   `json:"enabled" yaml:"enabled" ini:"enabled" toml:"enabled"`
	WebhookURL string `json:"webhook_url" yaml:"webhook_url" ini:"webhook_url" toml:"webhook_url"`
}

// WebhookNotifier Webhook通知器配置
type WebhookNotifier struct {
	Enabled bool              `json:"enabled" yaml:"enabled" ini:"enabled" toml:"enabled"`
	URL     string            `json:"url" yaml:"url" ini:"url" toml:"url"`
	Headers map[string]string `json:"headers" yaml:"headers" ini:"headers" toml:"headers"`
}

// AlertRule 告警规则配置
type AlertRule struct {
	ID          string  `json:"id" yaml:"id" ini:"id" toml:"id"`
	Name        string  `json:"name" yaml:"name" ini:"name" toml:"name"`
	Description string  `json:"description" yaml:"description" ini:"description" toml:"description"`
	Metric      string  `json:"metric" yaml:"metric" ini:"metric" toml:"metric"`
	Operator    string  `json:"operator" yaml:"operator" ini:"operator" toml:"operator"`
	Threshold   float64 `json:"threshold" yaml:"threshold" ini:"threshold" toml:"threshold"`
	Duration    int64   `json:"duration" yaml:"duration" ini:"duration" toml:"duration"` // 毫秒
	Enabled     bool    `json:"enabled" yaml:"enabled" ini:"enabled" toml:"enabled"`
	Severity    string  `json:"severity" yaml:"severity" ini:"severity" toml:"severity"`
}

// DefaultServerConfig 默认服务端配置
func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		BaseConfig:      DefaultBaseConfig(),
		ControlBindAddr: ":48086",
		DataBindAddr:    ":48087",
		MetricsBindAddr: ":48088",
		MetricsAuth: MetricsAuth{
			Username: "admin",
			Password: "admin",
		},
		Yamux: YamuxConfig{
			KeepaliveInterval:      10000000000,
			ConnectionWriteTimeout: 10000000000,
			StreamCloseTimeout:     5000000000,
		},
		HeartbeatTTL: 45000000000,
		RateLimit: RateLimitConfig{
			RequestsPerSecond: 100, // 默认每秒100请求
			Burst:             200, // 默认突发200
		},
		Alert: AlertConfig{
			Enabled: false,
			Email: EmailNotifier{
				Enabled: false,
			},
			DingTalk: DingTalkNotifier{
				Enabled: false,
			},
			Webhook: WebhookNotifier{
				Enabled: false,
			},
			Rules: []AlertRule{
				{
					Name:        "High Connection Count",
					Description: "Alert when connection count exceeds threshold",
					Metric:      "connections_total",
					Operator:    ">",
					Threshold:   1000,
					Duration:    30000, // 30秒
					Enabled:     true,
					Severity:    "warning",
				},
				{
					Name:        "High Error Rate",
					Description: "Alert when error rate exceeds threshold",
					Metric:      "error_rate",
					Operator:    ">",
					Threshold:   0.1,   // 10%
					Duration:    60000, // 60秒
					Enabled:     true,
					Severity:    "critical",
				},
			},
		},
	}
}

// Validate 验证配置
func (c *ServerConfig) Validate() error {
	if c.AuthToken == "" {
		return fmt.Errorf("auth_token is required")
	}
	return nil
}
