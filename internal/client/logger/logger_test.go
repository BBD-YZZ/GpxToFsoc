package logger

import (
	"testing"

	"gpxtofsoc/pkg/conf"
)

func TestNewLogger(t *testing.T) {
	// 测试创建日志实例
	config := &conf.ClientConfig{
		BaseConfig: conf.BaseConfig{
			LogLevel: "info",
		},
	}

	logger := NewLogger(config)
	if logger == nil {
		t.Fatal("NewLogger should return non-nil logger")
	}

	// 测试不同日志级别
	config.BaseConfig.LogLevel = "debug"
	debugLogger := NewLogger(config)
	if debugLogger == nil {
		t.Fatal("NewLogger should return non-nil logger for debug level")
	}

	config.BaseConfig.LogLevel = "warn"
	warnLogger := NewLogger(config)
	if warnLogger == nil {
		t.Fatal("NewLogger should return non-nil logger for warn level")
	}

	config.BaseConfig.LogLevel = "error"
	errorLogger := NewLogger(config)
	if errorLogger == nil {
		t.Fatal("NewLogger should return non-nil logger for error level")
	}

	config.BaseConfig.LogLevel = "invalid"
	defaultLogger := NewLogger(config)
	if defaultLogger == nil {
		t.Fatal("NewLogger should return non-nil logger for invalid level")
	}
}

func TestLoggerMethods(t *testing.T) {
	config := &conf.ClientConfig{
		BaseConfig: conf.BaseConfig{
			LogLevel: "debug",
		},
	}
	logger := NewLogger(config)

	// 测试Debug方法
	logger.Debug("debug message", map[string]interface{}{"key": "value"})

	// 测试Info方法
	logger.Info("info message", map[string]interface{}{"key": "value"})

	// 测试Warn方法
	logger.Warn("warn message", map[string]interface{}{"key": "value"})

	// 测试Error方法
	logger.Error("error message", nil, map[string]interface{}{"key": "value"})

	// 测试WithFields方法
	withFieldsLogger := logger.WithFields(map[string]interface{}{"context": "test"})
	if withFieldsLogger == nil {
		t.Fatal("WithFields should return non-nil logger")
	}

	// 测试WithFields后的方法
	withFieldsLogger.Info("info message with fields", map[string]interface{}{"key": "value"})
}
