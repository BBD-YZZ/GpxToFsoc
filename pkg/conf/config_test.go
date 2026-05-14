package conf

import (
	"os"
	"testing"
)

func TestDefaultServerConfig(t *testing.T) {
	config := DefaultServerConfig()

	if config.LogLevel != "info" {
		t.Errorf("expected log_level to be 'info', got '%s'", config.LogLevel)
	}

	if config.ControlBindAddr != ":48086" {
		t.Errorf("expected control_bind_addr to be ':48086', got '%s'", config.ControlBindAddr)
	}

	if config.DataBindAddr != ":48087" {
		t.Errorf("expected data_bind_addr to be ':48087', got '%s'", config.DataBindAddr)
	}

	if config.MetricsBindAddr != ":48088" {
		t.Errorf("expected metrics_bind_addr to be ':48088', got '%s'", config.MetricsBindAddr)
	}

	if config.MetricsAuth.Username != "admin" {
		t.Errorf("expected metrics_auth.username to be 'admin', got '%s'", config.MetricsAuth.Username)
	}

	if config.MetricsAuth.Password != "admin" {
		t.Errorf("expected metrics_auth.password to be 'admin', got '%s'", config.MetricsAuth.Password)
	}

	if config.Yamux.KeepaliveInterval != 10000000000 {
		t.Errorf("expected yamux.keepalive_interval to be 10000000000, got %d", config.Yamux.KeepaliveInterval)
	}

	if config.Yamux.ConnectionWriteTimeout != 10000000000 {
		t.Errorf("expected yamux.connection_write_timeout to be 10000000000, got %d", config.Yamux.ConnectionWriteTimeout)
	}

	if config.Yamux.StreamCloseTimeout != 5000000000 {
		t.Errorf("expected yamux.stream_close_timeout to be 5000000000, got %d", config.Yamux.StreamCloseTimeout)
	}

	if config.HeartbeatTTL != 45000000000 {
		t.Errorf("expected heartbeat_ttl to be 45000000000, got %d", config.HeartbeatTTL)
	}
}

func TestDefaultClientConfig(t *testing.T) {
	config := DefaultClientConfig()

	if config.LogLevel != "info" {
		t.Errorf("expected log_level to be 'info', got '%s'", config.LogLevel)
	}

	if config.HeartbeatInterval != 15000000000 {
		t.Errorf("expected heartbeat_interval to be 15000000000, got %d", config.HeartbeatInterval)
	}

	if config.ReconnectMin != 1000000000 {
		t.Errorf("expected reconnect_min to be 1000000000, got %d", config.ReconnectMin)
	}

	if config.ReconnectMax != 30000000000 {
		t.Errorf("expected reconnect_max to be 30000000000, got %d", config.ReconnectMax)
	}

	if config.Dial.Timeout != 8000000000 {
		t.Errorf("expected dial.timeout to be 8000000000, got %d", config.Dial.Timeout)
	}

	if config.Dial.KeepAlive != 30000000000 {
		t.Errorf("expected dial.keep_alive to be 30000000000, got %d", config.Dial.KeepAlive)
	}

	if config.Dial.FallbackDelay != 300000000 {
		t.Errorf("expected dial.fallback_delay to be 300000000, got %d", config.Dial.FallbackDelay)
	}

	if config.Dial.FailureThreshold != 5 {
		t.Errorf("expected dial.failure_threshold to be 5, got %d", config.Dial.FailureThreshold)
	}

	if config.Dial.CoolDown != 30000000000 {
		t.Errorf("expected dial.cool_down to be 30000000000, got %d", config.Dial.CoolDown)
	}

	if config.Dial.DNSStrategy != "system" {
		t.Errorf("expected dial.dns_strategy to be 'system', got '%s'", config.Dial.DNSStrategy)
	}

	if len(config.Dial.DNSServers) != 2 {
		t.Errorf("expected dial.dns_servers to have 2 entries, got %d", len(config.Dial.DNSServers))
	}

	if config.Dial.DNSTimeout != 2000000000 {
		t.Errorf("expected dial.dns_timeout to be 2000000000, got %d", config.Dial.DNSTimeout)
	}
}

func TestGetEnv(t *testing.T) {
	// 测试不存在的环境变量
	defaultValue := "default"
	value := GetEnv("GPX_TEST_NON_EXISTENT", defaultValue)
	if value != defaultValue {
		t.Errorf("expected GetEnv to return default value, got '%s'", value)
	}

	// 测试存在的环境变量
	testValue := "test_value"
	os.Setenv("GPX_TEST_EXISTENT", testValue)
	defer os.Unsetenv("GPX_TEST_EXISTENT")

	value = GetEnv("GPX_TEST_EXISTENT", defaultValue)
	if value != testValue {
		t.Errorf("expected GetEnv to return test value, got '%s'", value)
	}
}

func TestGetEnvBool(t *testing.T) {
	// 测试不存在的环境变量
	defaultValue := false
	value := GetEnvBool("GPX_TEST_NON_EXISTENT", defaultValue)
	if value != defaultValue {
		t.Errorf("expected GetEnvBool to return default value, got %t", value)
	}

	// 测试存在的环境变量（true）
	os.Setenv("GPX_TEST_TRUE", "true")
	defer os.Unsetenv("GPX_TEST_TRUE")

	value = GetEnvBool("GPX_TEST_TRUE", false)
	if !value {
		t.Errorf("expected GetEnvBool to return true, got %t", value)
	}

	// 测试存在的环境变量（false）
	os.Setenv("GPX_TEST_FALSE", "false")
	defer os.Unsetenv("GPX_TEST_FALSE")

	value = GetEnvBool("GPX_TEST_FALSE", true)
	if value {
		t.Errorf("expected GetEnvBool to return false, got %t", value)
	}
}

func TestGetEnvInt(t *testing.T) {
	// 测试不存在的环境变量
	defaultValue := 42
	value := GetEnvInt("GPX_TEST_NON_EXISTENT", defaultValue)
	if value != defaultValue {
		t.Errorf("expected GetEnvInt to return default value, got %d", value)
	}

	// 测试存在的环境变量
	testValue := 123
	os.Setenv("GPX_TEST_INT", "123")
	defer os.Unsetenv("GPX_TEST_INT")

	value = GetEnvInt("GPX_TEST_INT", defaultValue)
	if value != testValue {
		t.Errorf("expected GetEnvInt to return test value, got %d", value)
	}

	// 测试无效的整数环境变量
	os.Setenv("GPX_TEST_INVALID_INT", "not an integer")
	defer os.Unsetenv("GPX_TEST_INVALID_INT")

	value = GetEnvInt("GPX_TEST_INVALID_INT", defaultValue)
	if value != defaultValue {
		t.Errorf("expected GetEnvInt to return default value for invalid integer, got %d", value)
	}
}
