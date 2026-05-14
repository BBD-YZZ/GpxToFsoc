package net

import (
	"context"
	"net"
	"sync"
	"time"
)

// DefaultHeartbeat 默认心跳检测器
type DefaultHeartbeat struct {
	conn        net.Conn
	interval    time.Duration
	isAlive     bool
	mutex       sync.RWMutex
	ctx         context.Context
	cancel      context.CancelFunc
	stopChan    chan struct{}
}

// NewDefaultHeartbeat 创建默认心跳检测器
func NewDefaultHeartbeat(interval time.Duration) *DefaultHeartbeat {
	return &DefaultHeartbeat{
		interval: interval,
		isAlive:  true,
		stopChan: make(chan struct{}),
	}
}

// Start 启动心跳检测
func (h *DefaultHeartbeat) Start(ctx context.Context, conn net.Conn) {
	h.conn = conn
	h.ctx, h.cancel = context.WithCancel(ctx)

	// 启动心跳检测协程
	go h.heartbeatLoop()
}

// Stop 停止心跳检测
func (h *DefaultHeartbeat) Stop() {
	if h.cancel != nil {
		h.cancel()
	}
	close(h.stopChan)
	h.mutex.Lock()
	h.isAlive = false
	h.mutex.Unlock()
}

// IsAlive 检查连接是否活跃
func (h *DefaultHeartbeat) IsAlive() bool {
	h.mutex.RLock()
	defer h.mutex.RUnlock()
	return h.isAlive
}

// heartbeatLoop 心跳检测循环
func (h *DefaultHeartbeat) heartbeatLoop() {
	ticker := time.NewTicker(h.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// 发送心跳包
			if err := h.sendHeartbeat(); err != nil {
				h.mutex.Lock()
				h.isAlive = false
				h.mutex.Unlock()
				return
			}
		case <-h.ctx.Done():
			return
		case <-h.stopChan:
			return
		}
	}
}

// sendHeartbeat 发送心跳包
func (h *DefaultHeartbeat) sendHeartbeat() error {
	// 简化实现，实际应该根据协议发送心跳包
	// 这里我们通过设置写入超时来检测连接是否活跃
	deadline := time.Now().Add(h.interval / 2)
	if err := h.conn.SetWriteDeadline(deadline); err != nil {
		return err
	}

	// 发送一个空的心跳包
	// 注意：实际协议中应该有特定的心跳包格式
	_, err := h.conn.Write([]byte{0x00})
	if err != nil {
		return err
	}

	// 重置写入超时
	return h.conn.SetWriteDeadline(time.Time{})
}
