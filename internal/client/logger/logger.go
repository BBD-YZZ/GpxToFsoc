package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"gpxtofsoc/pkg/conf"
)

// Logger 日志接口
type Logger interface {
	Debug(message string, fields map[string]interface{})
	Info(message string, fields map[string]interface{})
	Warn(message string, fields map[string]interface{})
	Error(message string, err error, fields map[string]interface{})
	Fatal(message string, err error, fields map[string]interface{})
	WithFields(fields map[string]interface{}) Logger
}

// logger 日志实现
type logger struct {
	log zerolog.Logger
}

// NewLogger 创建日志实例
func NewLogger(config *conf.ClientConfig) Logger {
	// 配置zerolog
	zerolog.TimeFieldFormat = time.RFC3339
	zerolog.SetGlobalLevel(getLogLevel(config.LogLevel))

	// 创建控制台输出
	output := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: time.RFC3339,
		NoColor:     false,
	}

	// 创建日志实例，不使用Caller()以避免显示冗长的路径
	baseLogger := log.Output(output).With().Timestamp().Logger()

	return &logger{
		log: baseLogger,
	}
}

// getLogLevel 根据配置获取日志级别
func getLogLevel(level string) zerolog.Level {
	switch level {
	case "debug":
		return zerolog.DebugLevel
	case "info":
		return zerolog.InfoLevel
	case "warn":
		return zerolog.WarnLevel
	case "error":
		return zerolog.ErrorLevel
	default:
		return zerolog.InfoLevel
	}
}

// Debug 记录调试级别日志
func (l *logger) Debug(message string, fields map[string]interface{}) {
	l.log.Debug().Fields(fields).Msg(message)
}

// Info 记录信息级别日志
func (l *logger) Info(message string, fields map[string]interface{}) {
	l.log.Info().Fields(fields).Msg(message)
}

// Warn 记录警告级别日志
func (l *logger) Warn(message string, fields map[string]interface{}) {
	l.log.Warn().Fields(fields).Msg(message)
}

// Error 记录错误级别日志
func (l *logger) Error(message string, err error, fields map[string]interface{}) {
	l.log.Error().Err(err).Fields(fields).Msg(message)
}

// Fatal 记录致命级别日志并退出程序
func (l *logger) Fatal(message string, err error, fields map[string]interface{}) {
	l.log.Fatal().Err(err).Fields(fields).Msg(message)
}

// WithFields 创建带有额外字段的日志实例
func (l *logger) WithFields(fields map[string]interface{}) Logger {
	return &logger{
		log: l.log.With().Fields(fields).Logger(),
	}
}
