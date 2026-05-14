package auth

import (
	"net"
)

// Authenticator 认证接口
type Authenticator interface {
	Authenticate(conn net.Conn) (bool, error)
	ValidateToken(token string) bool
	CheckIP(ip string) bool
	ValidateProxyAuth(username, password string) bool
}

// AuthManager 认证管理器
type AuthManager struct {
	authConfig  *AuthConfig
	tokenStore  *TokenStore
	ipFilter    *IPFilter
	proxyAuth   *ProxyAuth
}

// NewAuthManager 创建新的认证管理器
func NewAuthManager(config *AuthConfig) *AuthManager {
	return &AuthManager{
		authConfig:  config,
		tokenStore:  NewTokenStore(),
		ipFilter:    NewIPFilter(config.IPWhitelist, config.IPBlacklist),
		proxyAuth:   NewProxyAuth(config.ProxyUsers),
	}
}

// Authenticate 执行认证
func (am *AuthManager) Authenticate(conn net.Conn) (bool, error) {
	// 检查IP
	if !am.ipFilter.CheckIP(conn.RemoteAddr().String()) {
		return false, nil
	}
	
	// 这里可以添加更复杂的认证逻辑
	return true, nil
}

// ValidateToken 验证token
func (am *AuthManager) ValidateToken(token string) bool {
	return am.tokenStore.ValidateToken(token)
}

// CheckIP 检查IP
func (am *AuthManager) CheckIP(ip string) bool {
	return am.ipFilter.CheckIP(ip)
}

// ValidateProxyAuth 验证代理认证
func (am *AuthManager) ValidateProxyAuth(username, password string) bool {
	return am.proxyAuth.Validate(username, password)
}
