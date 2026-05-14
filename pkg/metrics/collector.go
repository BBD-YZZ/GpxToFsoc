package metrics

import (
	"context"
	"runtime"
	"sync"
	"time"
)

// MetricsCollector 指标收集器
type MetricsCollector struct {
	metrics Metrics
	mu      sync.RWMutex
}

// NewMetricsCollector 创建指标收集器
func NewMetricsCollector(metrics Metrics) *MetricsCollector {
	return &MetricsCollector{
		metrics: metrics,
	}
}

// Collect 收集指标
func (mc *MetricsCollector) Collect(ctx context.Context) error {
	mc.collectSystemMetrics()
	mc.collectRuntimeMetrics()
	return nil
}

// Describe 描述指标
func (mc *MetricsCollector) Describe() []MetricDesc {
	return []MetricDesc{
		{
			Name:   "connections_total",
			Help:   "Total number of connections",
			Type:   GaugeType,
			Labels: []string{"type", "status"},
		},
		{
			Name:   "bytes_sent_total",
			Help:   "Total bytes sent",
			Type:   CounterType,
			Labels: []string{"client_id", "proxy_name"},
		},
		{
			Name:   "bytes_received_total",
			Help:   "Total bytes received",
			Type:   CounterType,
			Labels: []string{"client_id", "proxy_name"},
		},
		{
			Name:   "requests_total",
			Help:   "Total number of requests",
			Type:   CounterType,
			Labels: []string{"client_id", "proxy_name", "status"},
		},
		{
			Name:   "request_duration_seconds",
			Help:   "Request duration in seconds",
			Type:   HistogramType,
			Labels: []string{"client_id", "proxy_name"},
		},
		{
			Name:   "errors_total",
			Help:   "Total number of errors",
			Type:   CounterType,
			Labels: []string{"client_id", "proxy_name", "error_type"},
		},
		{
			Name:   "clients_connected",
			Help:   "Number of connected clients",
			Type:   GaugeType,
			Labels: []string{"status"},
		},
		{
			Name:   "proxy_status",
			Help:   "Proxy status",
			Type:   GaugeType,
			Labels: []string{"proxy_name", "status"},
		},
		{
			Name:   "system_memory_bytes",
			Help:   "System memory usage in bytes",
			Type:   GaugeType,
			Labels: []string{"type"},
		},
		{
			Name:   "system_goroutines",
			Help:   "Number of goroutines",
			Type:   GaugeType,
			Labels: nil,
		},
		{
			Name:   "system_cpu_percent",
			Help:   "System CPU usage percentage",
			Type:   GaugeType,
			Labels: nil,
		},
	}
}

// collectSystemMetrics 收集系统指标
func (mc *MetricsCollector) collectSystemMetrics() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	mc.metrics.SetGauge("system_memory_bytes", map[string]string{"type": "alloc"}, float64(m.Alloc))
	mc.metrics.SetGauge("system_memory_bytes", map[string]string{"type": "total_alloc"}, float64(m.TotalAlloc))
	mc.metrics.SetGauge("system_memory_bytes", map[string]string{"type": "sys"}, float64(m.Sys))
	mc.metrics.SetGauge("system_memory_bytes", map[string]string{"type": "heap_alloc"}, float64(m.HeapAlloc))
	mc.metrics.SetGauge("system_memory_bytes", map[string]string{"type": "heap_sys"}, float64(m.HeapSys))
	mc.metrics.SetGauge("system_memory_bytes", map[string]string{"type": "heap_idle"}, float64(m.HeapIdle))
	mc.metrics.SetGauge("system_memory_bytes", map[string]string{"type": "heap_inuse"}, float64(m.HeapInuse))

	mc.metrics.SetGauge("system_goroutines", nil, float64(runtime.NumGoroutine()))
}

// collectRuntimeMetrics 收集运行时指标
func (mc *MetricsCollector) collectRuntimeMetrics() {
	mc.metrics.SetGauge("system_cpu_percent", nil, 0)
}

// RecordConnection 记录连接
func (mc *MetricsCollector) RecordConnection(connType, status string) {
	labels := map[string]string{
		"type":   connType,
		"status": status,
	}
	mc.metrics.IncCounter("connections_total", labels, 1)
}

// RecordBytesSent 记录发送字节数
func (mc *MetricsCollector) RecordBytesSent(clientID, proxyName string, bytes int64) {
	labels := map[string]string{
		"client_id":  clientID,
		"proxy_name": proxyName,
	}
	mc.metrics.IncCounter("bytes_sent_total", labels, float64(bytes))
}

// RecordBytesReceived 记录接收字节数
func (mc *MetricsCollector) RecordBytesReceived(clientID, proxyName string, bytes int64) {
	labels := map[string]string{
		"client_id":  clientID,
		"proxy_name": proxyName,
	}
	mc.metrics.IncCounter("bytes_received_total", labels, float64(bytes))
}

// RecordRequest 记录请求
func (mc *MetricsCollector) RecordRequest(clientID, proxyName, status string) {
	labels := map[string]string{
		"client_id":  clientID,
		"proxy_name": proxyName,
		"status":     status,
	}
	mc.metrics.IncCounter("requests_total", labels, 1)
}

// RecordRequestDuration 记录请求持续时间
func (mc *MetricsCollector) RecordRequestDuration(clientID, proxyName string, duration time.Duration) {
	labels := map[string]string{
		"client_id":  clientID,
		"proxy_name": proxyName,
	}
	mc.metrics.ObserveHistogram("request_duration_seconds", labels, duration.Seconds())
}

// RecordError 记录错误
func (mc *MetricsCollector) RecordError(clientID, proxyName, errorType string) {
	labels := map[string]string{
		"client_id":  clientID,
		"proxy_name": proxyName,
		"error_type": errorType,
	}
	mc.metrics.IncCounter("errors_total", labels, 1)
}

// RecordClientConnected 记录客户端连接
func (mc *MetricsCollector) RecordClientConnected(status string) {
	labels := map[string]string{
		"status": status,
	}
	mc.metrics.SetGauge("clients_connected", labels, float64(mc.getClientCount(status)))
}

// RecordProxyStatus 记录代理状态
func (mc *MetricsCollector) RecordProxyStatus(proxyName, status string) {
	labels := map[string]string{
		"proxy_name": proxyName,
		"status":     status,
	}
	mc.metrics.SetGauge("proxy_status", labels, 1)
}

// getClientCount 获取客户端数量
func (mc *MetricsCollector) getClientCount(status string) int {
	mc.mu.RLock()
	defer mc.mu.RUnlock()
	return 0
}
