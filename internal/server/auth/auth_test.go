package auth

import (
	"net"
	"testing"
	"time"
)

// MockConn 模拟网络连接
type MockConn struct {
	remoteAddr string
}

func (m *MockConn) Read(b []byte) (n int, err error) {
	return 0, nil
}

func (m *MockConn) Write(b []byte) (n int, err error) {
	return len(b), nil
}

func (m *MockConn) Close() error {
	return nil
}

func (m *MockConn) LocalAddr() net.Addr {
	return nil
}

func (m *MockConn) RemoteAddr() net.Addr {
	return &mockAddr{addr: m.remoteAddr}
}

func (m *MockConn) SetDeadline(t time.Time) error {
	return nil
}

func (m *MockConn) SetReadDeadline(t time.Time) error {
	return nil
}

func (m *MockConn) SetWriteDeadline(t time.Time) error {
	return nil
}

// mockAddr 模拟网络地址
type mockAddr struct {
	addr string
}

func (m *mockAddr) Network() string {
	return "tcp"
}

func (m *mockAddr) String() string {
	return m.addr
}

func TestAuthManager_Authenticate(t *testing.T) {
	config := NewAuthConfig()
	manager := NewAuthManager(config)

	// 测试正常认证
	conn := &MockConn{remoteAddr: "127.0.0.1:12345"}
	result, err := manager.Authenticate(conn)
	if err != nil {
		t.Errorf("Authenticate error: %v", err)
	}
	if !result {
		t.Error("Authenticate should return true")
	}
}

func TestAuthManager_ValidateToken(t *testing.T) {
	config := NewAuthConfig()
	manager := NewAuthManager(config)

	// 测试无效token
	if manager.ValidateToken("invalid-token") {
		t.Error("ValidateToken should return false for invalid token")
	}

	// 测试有效token
	manager.tokenStore.AddToken("valid-token")
	if !manager.ValidateToken("valid-token") {
		t.Error("ValidateToken should return true for valid token")
	}
}

func TestIPFilter_CheckIP(t *testing.T) {
	// 测试黑名单
	filter := NewIPFilter([]string{}, []string{"192.168.1.1"})
	if filter.CheckIP("192.168.1.1:12345") {
		t.Error("CheckIP should return false for blacklisted IP")
	}

	// 测试白名单
	filter = NewIPFilter([]string{"192.168.1.1"}, []string{})
	if !filter.CheckIP("192.168.1.1:12345") {
		t.Error("CheckIP should return true for whitelisted IP")
	}
	if filter.CheckIP("192.168.1.2:12345") {
		t.Error("CheckIP should return false for non-whitelisted IP")
	}

	// 测试无白名单和黑名单
	filter = NewIPFilter([]string{}, []string{})
	if !filter.CheckIP("192.168.1.1:12345") {
		t.Error("CheckIP should return true when no whitelist or blacklist")
	}
}

func TestProxyAuth_Validate(t *testing.T) {
	users := map[string]string{
		"user1": "pass1",
		"user2": "pass2",
	}
	proxyAuth := NewProxyAuth(users)

	// 测试有效用户
	if !proxyAuth.Validate("user1", "pass1") {
		t.Error("Validate should return true for valid user")
	}

	// 测试无效用户
	if proxyAuth.Validate("user1", "wrong-pass") {
		t.Error("Validate should return false for invalid password")
	}
	if proxyAuth.Validate("non-existent", "pass1") {
		t.Error("Validate should return false for non-existent user")
	}
}
