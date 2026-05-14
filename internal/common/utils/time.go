package utils

import (
	"time"
)

// ParseDuration 解析时间字符串为Duration
func ParseDuration(s string) (time.Duration, error) {
	return time.ParseDuration(s)
}

// FormatDuration 格式化Duration为字符串
func FormatDuration(d time.Duration) string {
	return d.String()
}

// Now 获取当前时间
func Now() time.Time {
	return time.Now()
}

// Since 计算从t到现在的时长
func Since(t time.Time) time.Duration {
	return time.Since(t)
}

// Until 计算从现在到t的时长
func Until(t time.Time) time.Duration {
	return time.Until(t)
}

// Sleep 睡眠指定时长
func Sleep(d time.Duration) {
	time.Sleep(d)
}

// After 等待指定时长后返回
func After(d time.Duration) <-chan time.Time {
	return time.After(d)
}

// NewTicker 创建一个新的Ticker
func NewTicker(d time.Duration) *time.Ticker {
	return time.NewTicker(d)
}

// NewTimer 创建一个新的Timer
func NewTimer(d time.Duration) *time.Timer {
	return time.NewTimer(d)
}
