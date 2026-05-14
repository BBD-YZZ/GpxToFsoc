package p2p

import (
	"context"
	"testing"
	"time"
)

// TestP2PManager_Start_Stop 测试P2P管理器的启动和停止
func TestP2PManager_Start_Stop(t *testing.T) {
	config := DefaultConfig()
	config.ListenAddr = ":0"

	manager, err := NewP2PManager(config)
	if err != nil {
		t.Fatalf("NewP2PManager failed: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := manager.Start(ctx); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	if err := manager.Stop(ctx); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
}

// TestP2PManager_GetPeerID 测试获取PeerID
func TestP2PManager_GetPeerID(t *testing.T) {
	config := DefaultConfig()

	manager, err := NewP2PManager(config)
	if err != nil {
		t.Fatalf("NewP2PManager failed: %v", err)
	}

	peerID := manager.GetPeerID()
	if peerID == "" {
		t.Fatalf("GetPeerID returned empty string")
	}
}

// TestNATManager_DetectNATType 测试NAT类型检测
func TestNATManager_DetectNATType(t *testing.T) {
	config := DefaultConfig()

	natManager := NewNATManager(config)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	natType, err := natManager.DetectNATType(ctx)
	if err != nil {
		t.Fatalf("DetectNATType failed: %v", err)
	}

	if natType == NATTypeUnknown {
		t.Fatalf("DetectNATType returned unknown")
	}
}

// TestNATManager_GetPublicAddr 测试获取公网地址
func TestNATManager_GetPublicAddr(t *testing.T) {
	config := DefaultConfig()

	natManager := NewNATManager(config)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	publicAddr, err := natManager.GetPublicAddr(ctx)
	if err != nil {
		t.Fatalf("GetPublicAddr failed: %v", err)
	}

	if publicAddr == nil {
		t.Fatalf("GetPublicAddr returned nil")
	}
}

// TestFallbackManager_ConnectWithFallback 测试回退连接
func TestFallbackManager_ConnectWithFallback(t *testing.T) {
	config := DefaultConfig()

	fallbackManager := NewFallbackManager(config)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 测试连接到不存在的地址，应该失败
	addrs := []string{"127.0.0.1:9999"}
	_, err := fallbackManager.ConnectWithFallback(ctx, "test-peer", addrs)
	if err == nil {
		t.Fatalf("ConnectWithFallback should have failed")
	}
}
