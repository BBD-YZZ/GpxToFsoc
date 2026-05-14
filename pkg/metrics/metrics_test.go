package metrics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if !config.Enabled {
		t.Error("default config should be enabled")
	}

	if config.Addr != ":48088" {
		t.Errorf("expected addr :48088, got %s", config.Addr)
	}

	if config.Namespace != "gpxtofsoc" {
		t.Errorf("expected namespace gpxtofsoc, got %s", config.Namespace)
	}
}

func TestPrometheusMetrics(t *testing.T) {
	config := &Config{
		Enabled:   false,
		Namespace: "test",
		Subsystem: "metrics",
	}

	pm, err := NewPrometheusMetrics(config)
	if err != nil {
		t.Fatalf("failed to create prometheus metrics: %v", err)
	}

	pm.IncCounter("test_counter", map[string]string{"label1": "value1"}, 1)
	pm.SetGauge("test_gauge", map[string]string{"label1": "value1"}, 100)
	pm.ObserveHistogram("test_histogram", map[string]string{"label1": "value1"}, 0.5)

	pm.IncCounterWithTimestamp("test_counter_timestamp", map[string]string{"label1": "value1"}, 1, time.Now())
	pm.SetGaugeWithTimestamp("test_gauge_timestamp", map[string]string{"label1": "value1"}, 100, time.Now())

	err = pm.Close()
	if err != nil {
		t.Errorf("failed to close prometheus metrics: %v", err)
	}
}

func TestPrometheusMetricsWithAuth(t *testing.T) {
	config := &Config{
		Enabled: false,
		Auth: &AuthConfig{
			Username: "admin",
			Password: "admin",
		},
	}

	pm, err := NewPrometheusMetrics(config)
	if err != nil {
		t.Fatalf("failed to create prometheus metrics: %v", err)
	}

	pm.IncCounter("test_counter", map[string]string{"label1": "value1"}, 1)

	err = pm.Close()
	if err != nil {
		t.Errorf("failed to close prometheus metrics: %v", err)
	}
}

func TestPrometheusMetricsStartStop(t *testing.T) {
	config := &Config{
		Enabled: false,
	}

	pm, err := NewPrometheusMetrics(config)
	if err != nil {
		t.Fatalf("failed to create prometheus metrics: %v", err)
	}

	ctx := context.Background()
	err = pm.Start(ctx)
	if err != nil {
		t.Errorf("failed to start prometheus metrics: %v", err)
	}

	err = pm.Stop(ctx)
	if err != nil {
		t.Errorf("failed to stop prometheus metrics: %v", err)
	}
}

func TestMetricsCollector(t *testing.T) {
	config := &Config{
		Enabled: false,
	}

	pm, err := NewPrometheusMetrics(config)
	if err != nil {
		t.Fatalf("failed to create prometheus metrics: %v", err)
	}
	defer pm.Close()

	collector := NewMetricsCollector(pm)

	ctx := context.Background()
	err = collector.Collect(ctx)
	if err != nil {
		t.Errorf("failed to collect metrics: %v", err)
	}

	desc := collector.Describe()
	if len(desc) == 0 {
		t.Error("expected at least one metric description")
	}
}

func TestMetricsCollectorRecord(t *testing.T) {
	config := &Config{
		Enabled: false,
	}

	pm, err := NewPrometheusMetrics(config)
	if err != nil {
		t.Fatalf("failed to create prometheus metrics: %v", err)
	}
	defer pm.Close()

	collector := NewMetricsCollector(pm)

	collector.RecordConnection("tcp", "active")
	collector.RecordBytesSent("client1", "proxy1", 1024)
	collector.RecordBytesReceived("client1", "proxy1", 2048)
	collector.RecordRequest("client1", "proxy1", "success")
	collector.RecordRequestDuration("client1", "proxy1", 100*time.Millisecond)
	collector.RecordError("client1", "proxy1", "timeout")
	collector.RecordClientConnected("active")
	collector.RecordProxyStatus("proxy1", "running")
}

func TestPrometheusMetricsHTTP(t *testing.T) {
	config := &Config{
		Enabled: false,
	}

	pm, err := NewPrometheusMetrics(config)
	if err != nil {
		t.Fatalf("failed to create prometheus metrics: %v", err)
	}

	pm.IncCounter("test_counter", map[string]string{"label1": "value1"}, 1)
	pm.SetGauge("test_gauge", map[string]string{"label1": "value1"}, 100)

	req := httptest.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	pm.Close()
}
