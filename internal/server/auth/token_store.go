package auth

import (
	"sync"
)

// TokenStore token存储
type TokenStore struct {
	tokens map[string]bool
	mutex  sync.RWMutex
}

// NewTokenStore 创建新的token存储
func NewTokenStore() *TokenStore {
	return &TokenStore{
		tokens: make(map[string]bool),
	}
}

// AddToken 添加token
func (ts *TokenStore) AddToken(token string) {
	ts.mutex.Lock()
	defer ts.mutex.Unlock()
	ts.tokens[token] = true
}

// RemoveToken 移除token
func (ts *TokenStore) RemoveToken(token string) {
	ts.mutex.Lock()
	defer ts.mutex.Unlock()
	delete(ts.tokens, token)
}

// ValidateToken 验证token
func (ts *TokenStore) ValidateToken(token string) bool {
	ts.mutex.RLock()
	defer ts.mutex.RUnlock()
	_, exists := ts.tokens[token]
	return exists
}
