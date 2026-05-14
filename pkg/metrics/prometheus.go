package metrics

import (
	"context"
	"crypto/subtle"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// PrometheusMetrics Prometheus监控指标实现
type PrometheusMetrics struct {
	config      *Config
	registry    *prometheus.Registry
	counters    map[string]*prometheus.CounterVec
	gauges      map[string]*prometheus.GaugeVec
	histograms  map[string]*prometheus.HistogramVec
	server      *http.Server
	mu          sync.RWMutex
}

// NewPrometheusMetrics 创建Prometheus监控指标
func NewPrometheusMetrics(config *Config) (*PrometheusMetrics, error) {
	if config == nil {
		config = DefaultConfig()
	}

	pm := &PrometheusMetrics{
		config:     config,
		registry:   prometheus.NewRegistry(),
		counters:   make(map[string]*prometheus.CounterVec),
		gauges:     make(map[string]*prometheus.GaugeVec),
		histograms: make(map[string]*prometheus.HistogramVec),
	}

	return pm, nil
}

// IncCounter 增加计数器
func (pm *PrometheusMetrics) IncCounter(name string, labels map[string]string, value float64) {
	pm.mu.RLock()
	counter, ok := pm.counters[name]
	pm.mu.RUnlock()

	if !ok {
		pm.mu.Lock()
		counter = prometheus.NewCounterVec(prometheus.CounterOpts{
			Name:      pm.buildMetricName(name),
			Help:      fmt.Sprintf("%s counter", name),
			Namespace: pm.config.Namespace,
			Subsystem: pm.config.Subsystem,
		}, pm.getLabelKeys(labels))
		pm.registry.MustRegister(counter)
		pm.counters[name] = counter
		pm.mu.Unlock()
	}

	counter.With(labels).Add(value)
}

// SetGauge 设置仪表盘
func (pm *PrometheusMetrics) SetGauge(name string, labels map[string]string, value float64) {
	pm.mu.RLock()
	gauge, ok := pm.gauges[name]
	pm.mu.RUnlock()

	if !ok {
		pm.mu.Lock()
		gauge = prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name:      pm.buildMetricName(name),
			Help:      fmt.Sprintf("%s gauge", name),
			Namespace: pm.config.Namespace,
			Subsystem: pm.config.Subsystem,
		}, pm.getLabelKeys(labels))
		pm.registry.MustRegister(gauge)
		pm.gauges[name] = gauge
		pm.mu.Unlock()
	}

	gauge.With(labels).Set(value)
}

// ObserveHistogram 观察直方图
func (pm *PrometheusMetrics) ObserveHistogram(name string, labels map[string]string, value float64) {
	pm.mu.RLock()
	histogram, ok := pm.histograms[name]
	pm.mu.RUnlock()

	if !ok {
		pm.mu.Lock()
		histogram = prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:      pm.buildMetricName(name),
			Help:      fmt.Sprintf("%s histogram", name),
			Namespace: pm.config.Namespace,
			Subsystem: pm.config.Subsystem,
		}, pm.getLabelKeys(labels))
		pm.registry.MustRegister(histogram)
		pm.histograms[name] = histogram
		pm.mu.Unlock()
	}

	histogram.With(labels).Observe(value)
}

// IncCounterWithTimestamp 带时间戳的增加计数器
func (pm *PrometheusMetrics) IncCounterWithTimestamp(name string, labels map[string]string, value float64, timestamp time.Time) {
	pm.IncCounter(name, labels, value)
}

// SetGaugeWithTimestamp 带时间戳的设置仪表盘
func (pm *PrometheusMetrics) SetGaugeWithTimestamp(name string, labels map[string]string, value float64, timestamp time.Time) {
	pm.SetGauge(name, labels, value)
}

// Start 启动HTTP服务器
func (pm *PrometheusMetrics) Start(ctx context.Context) error {
	if !pm.config.Enabled {
		return nil
	}

	mux := http.NewServeMux()

	if pm.config.Auth != nil && pm.config.Auth.Username != "" && pm.config.Auth.Password != "" {
		mux.HandleFunc("/", pm.authHandler)
		mux.Handle("/metrics", pm.authMiddleware(promhttp.HandlerFor(pm.registry, promhttp.HandlerOpts{})))
	} else {
		mux.Handle("/metrics", promhttp.HandlerFor(pm.registry, promhttp.HandlerOpts{}))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/metrics", http.StatusFound)
		})
	}

	pm.server = &http.Server{
		Addr:    pm.config.Addr,
		Handler: mux,
	}

	go func() {
		if err := pm.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("metrics server error: %v\n", err)
		}
	}()

	return nil
}

// Stop 停止HTTP服务器
func (pm *PrometheusMetrics) Stop(ctx context.Context) error {
	if pm.server != nil {
		return pm.server.Shutdown(ctx)
	}
	return nil
}

// Close 关闭监控指标
func (pm *PrometheusMetrics) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return pm.Stop(ctx)
}

// buildMetricName 构建指标名称
func (pm *PrometheusMetrics) buildMetricName(name string) string {
	if pm.config.Subsystem != "" {
		return pm.config.Subsystem + "_" + name
	}
	return name
}

// getLabelKeys 获取标签键
func (pm *PrometheusMetrics) getLabelKeys(labels map[string]string) []string {
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	return keys
}

// authMiddleware 认证中间件
func (pm *PrometheusMetrics) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		username, password, ok := r.BasicAuth()
		if !ok {
			w.Header().Set("WWW-Authenticate", `Basic realm="metrics"`)
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Unauthorized"))
			return
		}

		if subtle.ConstantTimeCompare([]byte(username), []byte(pm.config.Auth.Username)) != 1 ||
			subtle.ConstantTimeCompare([]byte(password), []byte(pm.config.Auth.Password)) != 1 {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Unauthorized"))
			return
		}

		next.ServeHTTP(w, r)
	})
}

// authHandler 认证处理器
func (pm *PrometheusMetrics) authHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(`<html><head><title>Metrics</title></head><body><h1>Metrics</h1><p><a href="/metrics">Prometheus Metrics</a></p></body></html>`))
}
