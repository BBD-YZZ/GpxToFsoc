package auth

import (
	"sync"
)

// ProxyAuth 代理认证
type ProxyAuth struct {
	users map[string]string // username -> password
	mutex sync.RWMutex
}

// NewProxyAuth 创建新的代理认证
func NewProxyAuth(users map[string]string) *ProxyAuth {
	proxyAuth := &ProxyAuth{
		users: make(map[string]string),
	}
	
	// 加载用户
	if users != nil {
		for username, password := range users {
			proxyAuth.users[username] = password
		}
	}
	
	return proxyAuth
}

// Validate 验证用户名和密码
func (pa *ProxyAuth) Validate(username, password string) bool {
	pa.mutex.RLock()
	defer pa.mutex.RUnlock()
	storedPassword, exists := pa.users[username]
	return exists && storedPassword == password
}

// AddUser 添加用户
func (pa *ProxyAuth) AddUser(username, password string) {
	pa.mutex.Lock()
	defer pa.mutex.Unlock()
	pa.users[username] = password
}

// RemoveUser 移除用户
func (pa *ProxyAuth) RemoveUser(username string) {
	pa.mutex.Lock()
	defer pa.mutex.Unlock()
	delete(pa.users, username)
}
