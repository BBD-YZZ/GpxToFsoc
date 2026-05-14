package logger

import (
	"testing"

	"gpxtofsoc/pkg/conf"
)

// TestNewLogger 测试创建日志实例
func TestNewLogger(t *testing.T) {
	config := &conf.ServerConfig{
		BaseConfig: conf.BaseConfig{
			LogLevel: "info",
		},
	}

	logger := NewLogger(config)
	if logger == nil {
		t.Fatalf("NewLogger returned nil")
	}
}

// TestLogger_Debug 测试调试级别日志
func TestLogger_Debug(t *testing.T) {
	config := &conf.ServerConfig{
		BaseConfig: conf.BaseConfig{
			LogLevel: "debug",
		},
	}

	logger := NewLogger(config)
	fields := map[string]interface{}{
		"key": "value",
		"number": 123,
	}
	logger.Debug("Debug message", fields)
}

// TestLogger_Info 测试信息级别日志
func TestLogger_Info(t *testing.T) {
	config := &conf.ServerConfig{
		BaseConfig: conf.BaseConfig{
			LogLevel: "info",
		},
	}

	logger := NewLogger(config)
	fields := map[string]interface{}{
		"key": "value",
		"number": 123,
	}
	logger.Info("Info message", fields)
}

// TestLogger_Warn 测试警告级别日志
func TestLogger_Warn(t *testing.T) {
	config := &conf.ServerConfig{
		BaseConfig: conf.BaseConfig{
			LogLevel: "warn",
		},
	}

	logger := NewLogger(config)
	fields := map[string]interface{}{
		"key": "value",
		"number": 123,
	}
	logger.Warn("Warn message", fields)
}

// TestLogger_Error 测试错误级别日志
func TestLogger_Error(t *testing.T) {
	config := &conf.ServerConfig{
		BaseConfig: conf.BaseConfig{
			LogLevel: "error",
		},
	}

	logger := NewLogger(config)
	fields := map[string]interface{}{
		"key": "value",
		"number": 123,
	}
	err := &testError{message: "test error"}
	logger.Error("Error message", err, fields)
}

// TestLogger_WithFields 测试WithFields方法
func TestLogger_WithFields(t *testing.T) {
	config := &conf.ServerConfig{
		BaseConfig: conf.BaseConfig{
			LogLevel: "info",
		},
	}

	logger := NewLogger(config)
	fields := map[string]interface{}{
		"context": "test",
		"version": "1.0.0",
	}
	contextLogger := logger.WithFields(fields)
	if contextLogger == nil {
		t.Fatalf("WithFields returned nil")
	}

	// 测试带上下文的日志
	contextLogger.Info("Contextual info message", map[string]interface{}{
		"action": "test",
	})
}

// testError 测试错误类型
type testError struct {
	message string
}

func (e *testError) Error() string {
	return e.message
}
