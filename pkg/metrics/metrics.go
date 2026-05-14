package metrics

import (
	"context"
	"time"
)

// Metrics 监控指标接口
type Metrics interface {
	// IncCounter 增加计数器
	IncCounter(name string, labels map[string]string, value float64)
	// SetGauge 设置仪表盘
	SetGauge(name string, labels map[string]string, value float64)
	// ObserveHistogram 观察直方图
	ObserveHistogram(name string, labels map[string]string, value float64)
	// IncCounterWithTimestamp 带时间戳的增加计数器
	IncCounterWithTimestamp(name string, labels map[string]string, value float64, timestamp time.Time)
	// SetGaugeWithTimestamp 带时间戳的设置仪表盘
	SetGaugeWithTimestamp(name string, labels map[string]string, value float64, timestamp time.Time)
	// Close 关闭监控指标
	Close() error
}

// Collector 指标收集器接口
type Collector interface {
	// Collect 收集指标
	Collect(ctx context.Context) error
	// Describe 描述指标
	Describe() []MetricDesc
}

// MetricDesc 指标描述
type MetricDesc struct {
	Name   string
	Help   string
	Type   MetricType
	Labels []string
}

// MetricType 指标类型
type MetricType string

const (
	// CounterType 计数器类型
	CounterType MetricType = "counter"
	// GaugeType 仪表盘类型
	GaugeType MetricType = "gauge"
	// HistogramType 直方图类型
	HistogramType MetricType = "histogram"
	// SummaryType 摘要类型
	SummaryType MetricType = "summary"
)

// Config 监控指标配置
type Config struct {
	// 是否启用
	Enabled bool
	// 监听地址
	Addr string
	// 认证信息
	Auth *AuthConfig
	// 指标命名空间
	Namespace string
	// 指标子系统
	Subsystem string
}

// AuthConfig 认证配置
type AuthConfig struct {
	// 用户名
	Username string
	// 密码
	Password string
}

// DefaultConfig 默认监控指标配置
func DefaultConfig() *Config {
	return &Config{
		Enabled:   true,
		Addr:      ":48088",
		Namespace: "gpxtofsoc",
		Subsystem: "",
	}
}
