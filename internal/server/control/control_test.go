package control

import (
	"net"
	"testing"
	"time"

	"gpxtofsoc/pkg/conf"
)

// MockTransport 模拟传输层
type MockTransport struct{}

// Dial 模拟拨号
func (m *MockTransport) Dial(addr string) (net.Conn, error) {
	return nil, nil
}

// Listen 模拟监听
func (m *MockTransport) Listen(addr string) (net.Listener, error) {
	return nil, nil
}

// TestNewController 测试创建控制模块
func TestNewController(t *testing.T) {
	config := &conf.ServerConfig{
		ControlBindAddr: ":48086",
		AuthToken:       "test-token",
		HeartbeatTTL:    45000000000,
	}

	controller := NewController(config)

	if controller == nil {
		t.Fatalf("NewController returned nil")
	}
}

// TestController_RegisterClient 测试注册客户端
func TestController_RegisterClient(t *testing.T) {
	config := &conf.ServerConfig{
		ControlBindAddr: ":48086",
		AuthToken:       "test-token",
		HeartbeatTTL:    45000000000,
	}

	controller := NewController(config)

	client := &Client{
		ID:            "test-client",
		AuthToken:     "test-token",
		Status:        "online",
		LastHeartbeat: time.Now(),
		Metadata:      make(map[string]string),
	}

	err := controller.RegisterClient(client)
	if err != nil {
		t.Fatalf("RegisterClient failed: %v", err)
	}

	registeredClient := controller.GetClient("test-client")
	if registeredClient == nil {
		t.Fatalf("GetClient returned nil")
	}

	if registeredClient.ID != "test-client" {
		t.Fatalf("Expected client ID 'test-client', got '%s'", registeredClient.ID)
	}
}

// TestController_UnregisterClient 测试注销客户端
func TestController_UnregisterClient(t *testing.T) {
	config := &conf.ServerConfig{
		ControlBindAddr: ":48086",
		AuthToken:       "test-token",
		HeartbeatTTL:    45000000000,
	}

	controller := NewController(config)

	client := &Client{
		ID:            "test-client",
		AuthToken:     "test-token",
		Status:        "online",
		LastHeartbeat: time.Now(),
		Metadata:      make(map[string]string),
	}

	controller.RegisterClient(client)

	err := controller.UnregisterClient("test-client")
	if err != nil {
		t.Fatalf("UnregisterClient failed: %v", err)
	}

	registeredClient := controller.GetClient("test-client")
	if registeredClient != nil {
		t.Fatalf("GetClient should return nil after unregister")
	}
}

// TestController_ListClients 测试列出客户端
func TestController_ListClients(t *testing.T) {
	config := &conf.ServerConfig{
		ControlBindAddr: ":48086",
		AuthToken:       "test-token",
		HeartbeatTTL:    45000000000,
	}

	controller := NewController(config)

	client1 := &Client{
		ID:            "client1",
		AuthToken:     "test-token",
		Status:        "online",
		LastHeartbeat: time.Now(),
		Metadata:      make(map[string]string),
	}

	client2 := &Client{
		ID:            "client2",
		AuthToken:     "test-token",
		Status:        "online",
		LastHeartbeat: time.Now(),
		Metadata:      make(map[string]string),
	}

	controller.RegisterClient(client1)
	controller.RegisterClient(client2)

	clients := controller.ListClients()
	if len(clients) != 2 {
		t.Fatalf("Expected 2 clients, got %d", len(clients))
	}
}

// TestController_ValidateProxyConfig 测试验证代理配置
func TestController_ValidateProxyConfig(t *testing.T) {
	config := &conf.ServerConfig{
		ControlBindAddr: ":48086",
		AuthToken:       "test-token",
		HeartbeatTTL:    45000000000,
	}

	controller := NewController(config).(*controller)

	// 测试TCP代理配置
	tcpProxy := &ProxyConfig{
		Name:       "test-tcp",
		Type:       "tcp",
		RemoteAddr: ":8080",
		LocalAddr:  "127.0.0.1:80",
		AllowCIDRs: []string{"0.0.0.0/0"},
	}

	err := controller.validateProxyConfig(tcpProxy)
	if err != nil {
		t.Fatalf("validateProxyConfig failed for TCP proxy: %v", err)
	}

	// 测试SOCKS5代理配置
	socksProxy := &ProxyConfig{
		Name:       "test-socks",
		Type:       "socks5",
		RemoteAddr: ":1080",
		AllowCIDRs: []string{"0.0.0.0/0"},
	}

	err = controller.validateProxyConfig(socksProxy)
	if err != nil {
		t.Fatalf("validateProxyConfig failed for SOCKS5 proxy: %v", err)
	}

	// 测试HTTP代理配置
	httpProxy := &ProxyConfig{
		Name:       "test-http",
		Type:       "http",
		RemoteAddr: ":8080",
		AllowCIDRs: []string{"0.0.0.0/0"},
	}

	err = controller.validateProxyConfig(httpProxy)
	if err != nil {
		t.Fatalf("validateProxyConfig failed for HTTP proxy: %v", err)
	}

	// 测试缺少名称的配置
	noNameProxy := &ProxyConfig{
		Type:       "tcp",
		RemoteAddr: ":8080",
		LocalAddr:  "127.0.0.1:80",
		AllowCIDRs: []string{"0.0.0.0/0"},
	}

	err = controller.validateProxyConfig(noNameProxy)
	if err == nil {
		t.Fatalf("validateProxyConfig should fail for proxy without name")
	}

	// 测试缺少类型的配置
	noTypeProxy := &ProxyConfig{
		Name:       "test",
		RemoteAddr: ":8080",
		LocalAddr:  "127.0.0.1:80",
		AllowCIDRs: []string{"0.0.0.0/0"},
	}

	err = controller.validateProxyConfig(noTypeProxy)
	if err == nil {
		t.Fatalf("validateProxyConfig should fail for proxy without type")
	}

	// 测试缺少远程地址的配置
	noRemoteAddrProxy := &ProxyConfig{
		Name:       "test",
		Type:       "tcp",
		LocalAddr:  "127.0.0.1:80",
		AllowCIDRs: []string{"0.0.0.0/0"},
	}

	err = controller.validateProxyConfig(noRemoteAddrProxy)
	if err == nil {
		t.Fatalf("validateProxyConfig should fail for proxy without remote address")
	}

	// 测试TCP代理缺少本地地址的配置
	tcpNoLocalAddrProxy := &ProxyConfig{
		Name:       "test",
		Type:       "tcp",
		RemoteAddr: ":8080",
		AllowCIDRs: []string{"0.0.0.0/0"},
	}

	err = controller.validateProxyConfig(tcpNoLocalAddrProxy)
	if err == nil {
		t.Fatalf("validateProxyConfig should fail for TCP proxy without local address")
	}
}
