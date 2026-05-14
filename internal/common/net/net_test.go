package net

import (
	"testing"
	"time"
)

// TestDefaultDialer_Dial 测试默认网络连接管理器
func TestDefaultDialer_Dial(t *testing.T) {
	config := DefaultNetworkConfig()
	dialer := NewDefaultDialer(config)

	// 测试连接到本地回环地址
	conn, err := dialer.Dial("tcp", "127.0.0.1:8080")
	if err == nil {
		conn.Close()
		t.Log("Dial to local address succeeded")
	} else {
		t.Logf("Dial to local address failed (expected): %v", err)
	}
}

// TestDefaultDialer_SetTimeout 测试设置连接超时
func TestDefaultDialer_SetTimeout(t *testing.T) {
	config := DefaultNetworkConfig()
	dialer := NewDefaultDialer(config)

	// 设置新的超时时间
	newTimeout := 1 * time.Second
	dialer.SetTimeout(newTimeout)

	// 验证超时时间是否设置成功
	if dialer.GetTimeout() != newTimeout {
		t.Fatalf("Expected timeout %v, got %v", newTimeout, dialer.GetTimeout())
	}
}

// TestDefaultDNSResolver_Resolve 测试DNS解析
func TestDefaultDNSResolver_Resolve(t *testing.T) {
	config := DefaultNetworkConfig()
	resolver := NewDefaultDNSResolver(config)

	// 测试解析域名
	ips, err := resolver.Resolve("localhost")
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}

	if len(ips) == 0 {
		t.Fatalf("Resolve returned no IPs")
	}

	t.Logf("Resolved IPs: %v", ips)
}

// TestDefaultDNSResolver_SetTimeout 测试设置DNS解析超时
func TestDefaultDNSResolver_SetTimeout(t *testing.T) {
	config := DefaultNetworkConfig()
	resolver := NewDefaultDNSResolver(config)

	// 设置新的超时时间
	newTimeout := 1 * time.Second
	resolver.SetTimeout(newTimeout)

	// 验证超时时间是否设置成功
	if resolver.GetTimeout() != newTimeout {
		t.Fatalf("Expected timeout %v, got %v", newTimeout, resolver.GetTimeout())
	}
}

// TestDefaultHeartbeat 测试心跳检测
func TestDefaultHeartbeat(t *testing.T) {
	heartbeat := NewDefaultHeartbeat(100 * time.Millisecond)

	// 测试IsAlive方法
	if !heartbeat.IsAlive() {
		t.Fatalf("Expected heartbeat to be alive")
	}

	// 测试Stop方法
	heartbeat.Stop()

	if heartbeat.IsAlive() {
		t.Fatalf("Expected heartbeat to be stopped")
	}
}
