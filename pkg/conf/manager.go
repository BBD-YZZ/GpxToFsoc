package conf

import (
	"fmt"
)

// Manager 配置管理器
type Manager struct {
	configFile string
}

// NewManager 创建配置管理器
func NewManager(configFile string) *Manager {
	return &Manager{
		configFile: configFile,
	}
}

// LoadServerConfig 加载服务端配置
func (m *Manager) LoadServerConfig() (*ServerConfig, error) {
	config := DefaultServerConfig()

	// 从文件加载配置
	if m.configFile != "" {
		if err := LoadFile(m.configFile, &config); err != nil {
			return nil, fmt.Errorf("load config file error: %v", err)
		}
	}

	// 从环境变量加载配置
	if err := LoadEnv("GPX_SERVER_", &config); err != nil {
		return nil, fmt.Errorf("load env error: %v", err)
	}

	// 验证配置
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("validate config error: %v", err)
	}

	return &config, nil
}

// LoadClientConfig 加载客户端配置
func (m *Manager) LoadClientConfig() (*ClientConfig, error) {
	config := DefaultClientConfig()

	// 从文件加载配置
	if m.configFile != "" {
		if err := LoadFile(m.configFile, &config); err != nil {
			return nil, fmt.Errorf("load config file error: %v", err)
		}
	}

	// 从环境变量加载配置
	if err := LoadEnv("GPX_CLIENT_", &config); err != nil {
		return nil, fmt.Errorf("load env error: %v", err)
	}

	// 验证配置
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("validate config error: %v", err)
	}

	return &config, nil
}
