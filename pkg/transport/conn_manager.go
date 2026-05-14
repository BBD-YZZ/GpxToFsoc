package transport

import (
	"fmt"
	"sync"
	"time"
)

// ConnManager 连接管理器
type ConnManager struct {
	trans  Transport
	config *Config
	conns  map[string]Conn
	mu     sync.RWMutex
}

// NewConnManager 创建连接管理器
func NewConnManager(trans Transport, config *Config) *ConnManager {
	if config == nil {
		config = DefaultConfig()
	}

	return &ConnManager{
		trans:  trans,
		config: config,
		conns:  make(map[string]Conn),
	}
}

// GetConn 获取连接
func (cm *ConnManager) GetConn(addr string) (Conn, error) {
	cm.mu.RLock()
	conn, ok := cm.conns[addr]
	cm.mu.RUnlock()

	if ok {
		return conn, nil
	}

	// 建立新连接
	conn, err := cm.trans.Dial(addr)
	if err != nil {
		return nil, err
	}

	cm.mu.Lock()
	cm.conns[addr] = conn
	cm.mu.Unlock()

	// 启动心跳检测
	go cm.heartbeat(conn, addr)

	return conn, nil
}

// CloseConn 关闭连接
func (cm *ConnManager) CloseConn(addr string) error {
	cm.mu.Lock()
	conn, ok := cm.conns[addr]
	if ok {
		delete(cm.conns, addr)
	}
	cm.mu.Unlock()

	if ok {
		return conn.Close()
	}

	return nil
}

// Close 关闭所有连接
func (cm *ConnManager) Close() error {
	cm.mu.Lock()
	conns := cm.conns
	cm.conns = make(map[string]Conn)
	cm.mu.Unlock()

	for _, conn := range conns {
		conn.Close()
	}

	return nil
}

// heartbeat 心跳检测
func (cm *ConnManager) heartbeat(conn Conn, addr string) {
	ticker := time.NewTicker(cm.config.HeartbeatInterval)
	defer ticker.Stop()

	for {
		<-ticker.C

		// 发送心跳包
		// 这里简单实现，实际应用中需要根据协议定义心跳包格式
		_, err := conn.Write([]byte("ping"))
		if err != nil {
			// 连接失败，尝试重连
			cm.reconnect(addr)
			return
		}

		// 设置读取超时
		conn.SetReadDeadline(time.Now().Add(cm.config.ReadTimeout))

		// 读取心跳响应
		buf := make([]byte, 4)
		_, err = conn.Read(buf)
		if err != nil {
			// 连接失败，尝试重连
			cm.reconnect(addr)
			return
		}
	}
}

// reconnect 重连
func (cm *ConnManager) reconnect(addr string) {
	attempts := 0

	for attempts < cm.config.MaxReconnectAttempts {
		attempts++

		// 等待重连间隔
		time.Sleep(cm.config.ReconnectInterval)

		// 建立新连接
		conn, err := cm.trans.Dial(addr)
		if err != nil {
			fmt.Printf("reconnect to %s failed: %v\n", addr, err)
			continue
		}

		// 更新连接
		cm.mu.Lock()
		cm.conns[addr] = conn
		cm.mu.Unlock()

		// 启动心跳检测
		go cm.heartbeat(conn, addr)

		fmt.Printf("reconnect to %s success\n", addr)
		return
	}

	// 重连失败，移除连接
	cm.mu.Lock()
	delete(cm.conns, addr)
	cm.mu.Unlock()

	fmt.Printf("max reconnect attempts reached for %s\n", addr)
}
