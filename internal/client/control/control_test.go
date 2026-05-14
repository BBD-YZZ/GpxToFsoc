package control

import (
	"net"
	"testing"
	"time"

	"gpxtofsoc/internal/client/logger"
	"gpxtofsoc/pkg/conf"
)

// TestNewController 测试创建控制模块实例
func TestNewController(t *testing.T) {
	config := &conf.ClientConfig{
		BaseConfig: conf.BaseConfig{
			LogLevel: "info",
		},
		ServerControlAddr: "localhost:48086",
		ServerDataAddr:    "localhost:48087",
		AuthToken:         "test-token",
		ClientID:          "test-client",
	}

	log := logger.NewLogger(config)
	controller := NewController(config, log)
	if controller == nil {
		t.Fatalf("NewController returned nil")
	}
}

// TestController_StartStop 测试启动和停止控制模块
func TestController_StartStop(t *testing.T) {
	config := &conf.ClientConfig{
		BaseConfig: conf.BaseConfig{
			LogLevel: "info",
		},
		ServerControlAddr: "localhost:48086",
		ServerDataAddr:    "localhost:48087",
		AuthToken:         "test-token",
		ClientID:          "test-client",
	}

	log := logger.NewLogger(config)
	controller := NewController(config, log)

	// 启动控制模块
	if err := controller.Start(); err != nil {
		t.Fatalf("Failed to start controller: %v", err)
	}

	// 等待一段时间
	time.Sleep(1 * time.Second)

	// 停止控制模块
	if err := controller.Stop(); err != nil {
		t.Fatalf("Failed to stop controller: %v", err)
	}
}

// TestController_RegisterProxy 测试注册代理
func TestController_RegisterProxy(t *testing.T) {
	config := &conf.ClientConfig{
		BaseConfig: conf.BaseConfig{
			LogLevel: "info",
		},
		ServerControlAddr: "localhost:48086",
		ServerDataAddr:    "localhost:48087",
		AuthToken:         "test-token",
		ClientID:          "test-client",
	}

	log := logger.NewLogger(config)
	controller := NewController(config, log)

	// 启动控制模块
	if err := controller.Start(); err != nil {
		t.Fatalf("Failed to start controller: %v", err)
	}

	// 等待一段时间
	time.Sleep(1 * time.Second)

	// 注册代理
	proxy := conf.ProxyConfig{
		Name:       "test-proxy",
		Type:       "tcp",
		RemoteAddr: "localhost:8080",
		LocalAddr:  "127.0.0.1:8080",
	}

	// 由于服务端未启动，注册代理应该失败
	err := controller.RegisterProxy(proxy)
	if err == nil {
		t.Fatalf("RegisterProxy should have failed when server is not running")
	}

	// 停止控制模块
	if err := controller.Stop(); err != nil {
		t.Fatalf("Failed to stop controller: %v", err)
	}
}

// TestController_UnregisterProxy 测试注销代理
func TestController_UnregisterProxy(t *testing.T) {
	config := &conf.ClientConfig{
		BaseConfig: conf.BaseConfig{
			LogLevel: "info",
		},
		ServerControlAddr: "localhost:48086",
		ServerDataAddr:    "localhost:48087",
		AuthToken:         "test-token",
		ClientID:          "test-client",
	}

	log := logger.NewLogger(config)
	controller := NewController(config, log)

	// 启动控制模块
	if err := controller.Start(); err != nil {
		t.Fatalf("Failed to start controller: %v", err)
	}

	// 等待一段时间
	time.Sleep(1 * time.Second)

	// 注销代理
	err := controller.UnregisterProxy("test-proxy")
	if err == nil {
		t.Fatalf("UnregisterProxy should have failed when server is not running")
	}

	// 停止控制模块
	if err := controller.Stop(); err != nil {
		t.Fatalf("Failed to stop controller: %v", err)
	}
}

// TestController_GetConnection 测试获取连接
func TestController_GetConnection(t *testing.T) {
	config := &conf.ClientConfig{
		BaseConfig: conf.BaseConfig{
			LogLevel: "info",
		},
		ServerControlAddr: "localhost:48086",
		ServerDataAddr:    "localhost:48087",
		AuthToken:         "test-token",
		ClientID:          "test-client",
	}

	log := logger.NewLogger(config)
	controller := NewController(config, log)

	// 启动控制模块
	if err := controller.Start(); err != nil {
		t.Fatalf("Failed to start controller: %v", err)
	}

	// 等待一段时间
	time.Sleep(1 * time.Second)

	// 获取连接
	conn, err := controller.GetConnection()
	if err == nil {
		t.Fatalf("GetConnection should have failed when server is not running")
	}
	if conn != nil {
		t.Fatalf("GetConnection should have returned nil when server is not running")
	}

	// 停止控制模块
	if err := controller.Stop(); err != nil {
		t.Fatalf("Failed to stop controller: %v", err)
	}
}

// mockConn 模拟连接
type mockConn struct {
	net.Conn
}

// Read 模拟读取
func (c *mockConn) Read(b []byte) (n int, err error) {
	return 0, nil
}

// Write 模拟写入
func (c *mockConn) Write(b []byte) (n int, err error) {
	return len(b), nil
}

// Close 模拟关闭
func (c *mockConn) Close() error {
	return nil
}

// LocalAddr 模拟获取本地地址
func (c *mockConn) LocalAddr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 12345}
}

// RemoteAddr 模拟获取远程地址
func (c *mockConn) RemoteAddr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 48086}
}

// SetDeadline 模拟设置超时时间
func (c *mockConn) SetDeadline(t time.Time) error {
	return nil
}

// SetReadDeadline 模拟设置读取超时时间
func (c *mockConn) SetReadDeadline(t time.Time) error {
	return nil
}

// SetWriteDeadline 模拟设置写入超时时间
func (c *mockConn) SetWriteDeadline(t time.Time) error {
	return nil
}
