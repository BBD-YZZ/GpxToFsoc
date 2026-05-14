package auth

// AuthConfig 认证配置
type AuthConfig struct {
	Enabled      bool              `json:"enabled"`
	TokenAuth    bool              `json:"tokenAuth"`
	IPWhitelist  []string          `json:"ipWhitelist"`
	IPBlacklist  []string          `json:"ipBlacklist"`
	ProxyAuth    bool              `json:"proxyAuth"`
	ProxyUsers   map[string]string `json:"proxyUsers"`
}

// NewAuthConfig 创建新的认证配置
func NewAuthConfig() *AuthConfig {
	return &AuthConfig{
		Enabled:      true,
		TokenAuth:    false,
		IPWhitelist:  []string{},
		IPBlacklist:  []string{},
		ProxyAuth:    false,
		ProxyUsers:   make(map[string]string),
	}
}
