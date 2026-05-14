package ratelimit

import (
	"context"

	"golang.org/x/time/rate"
)

// RateLimiter 请求速率限制器
type RateLimiter struct {
	limiter *rate.Limiter
}

// NewRateLimiter 创建速率限制器
// rate: 每秒允许的请求数
// burst: 最大突发请求数
func NewRateLimiter(r rate.Limit, burst int) *RateLimiter {
	return &RateLimiter{
		limiter: rate.NewLimiter(r, burst),
	}
}

// Allow 检查是否允许请求
func (rl *RateLimiter) Allow() bool {
	return rl.limiter.Allow()
}

// Wait 阻塞等待直到允许请求
func (rl *RateLimiter) Wait() error {
	return rl.limiter.Wait(context.TODO())
}

// SetLimit 设置新的速率限制
func (rl *RateLimiter) SetLimit(r rate.Limit) {
	rl.limiter.SetLimit(r)
}

// SetBurst 设置新的突发限制
func (rl *RateLimiter) SetBurst(burst int) {
	rl.limiter.SetBurst(burst)
}

// Limiter 返回底层的 rate.Limiter
func (rl *RateLimiter) Limiter() *rate.Limiter {
	return rl.limiter
}
