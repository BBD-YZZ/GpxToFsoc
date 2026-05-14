package config

import (
	"fmt"
	"os"

	"gpxtofsoc/internal/client/logger"
	"gpxtofsoc/pkg/conf"
)

// ConfigManager 配置管理器接口
type ConfigManager interface {
	Load() error
	GetConfig() *conf.ClientConfig
	Validate() error
	Watch() error
	Close() error
}

// configManager 配置管理器实现
type configManager struct {
	configPath string
	config     *conf.ClientConfig
	watchers   []Watcher
	logger     logger.Logger
}

// Watcher 配置文件监听器接口
type Watcher interface {
	Start() error
	Stop() error
	OnChange(func())
}

// NewConfigManager 创建配置管理器
func NewConfigManager(configPath string, logger logger.Logger) ConfigManager {
	return &configManager{
		configPath: configPath,
		config:     &conf.ClientConfig{},
		watchers:   make([]Watcher, 0),
		logger:     logger,
	}
}

// Load 加载配置
func (cm *configManager) Load() error {
	// 检查配置文件是否存在
	if _, err := os.Stat(cm.configPath); os.IsNotExist(err) {
		return fmt.Errorf("config file not found: %s", cm.configPath)
	}

	// 加载配置文件
	err := cm.loadConfigFile()
	if err != nil {
		return fmt.Errorf("failed to load config file: %v", err)
	}

	// 应用环境变量覆盖
	cm.applyEnvOverrides()

	// 应用命令行参数覆盖
	// 这里暂时省略，后续实现

	// 验证配置
	err = cm.Validate()
	if err != nil {
		return fmt.Errorf("invalid config: %v", err)
	}

	return nil
}

// GetConfig 获取配置
func (cm *configManager) GetConfig() *conf.ClientConfig {
	return cm.config
}

// Validate 验证配置
func (cm *configManager) Validate() error {
	// 使用ClientConfig的Validate方法验证基本配置
	if err := cm.config.Validate(); err != nil {
		return err
	}

	// 验证代理配置
	for i, proxy := range cm.config.Proxies {
		if proxy.Name == "" {
			return fmt.Errorf("proxy %d name is required", i)
		}

		if proxy.Type == "" {
			return fmt.Errorf("proxy %d type is required", i)
		}

		if proxy.RemoteAddr == "" {
			return fmt.Errorf("proxy %d remote_addr is required", i)
		}

		if proxy.Type == "tcp" && proxy.LocalAddr == "" {
			return fmt.Errorf("proxy %d local_addr is required for tcp type", i)
		}
	}

	return nil
}

// Watch 监控配置文件变化
func (cm *configManager) Watch() error {
	// 创建文件监听器
	watcher, err := NewFileWatcher(cm.configPath)
	if err != nil {
		return fmt.Errorf("failed to create file watcher: %v", err)
	}

	// 设置变化回调
	watcher.OnChange(func() {
		// 重新加载配置
		err := cm.Load()
		if err != nil {
			// fmt.Printf("Failed to reload config: %v\n", err)
			cm.logger.Error("Failed to reload config", err, nil)
		} else {
			// fmt.Println("Config reloaded successfully")
			cm.logger.Info("Config reloaded successfully", map[string]interface{}{
				"config_path": cm.configPath,
			})
		}
	})

	// 启动监听器
	err = watcher.Start()
	if err != nil {
		return fmt.Errorf("failed to start file watcher: %v", err)
	}

	// 添加到监听器列表
	cm.watchers = append(cm.watchers, watcher)

	return nil
}

// Close 关闭配置管理器
func (cm *configManager) Close() error {
	// 停止所有监听器
	for _, watcher := range cm.watchers {
		if err := watcher.Stop(); err != nil {
			return fmt.Errorf("failed to stop watcher: %v", err)
		}
	}

	return nil
}

// loadConfigFile 加载配置文件
func (cm *configManager) loadConfigFile() error {
	// 使用conf包的LoadFile函数加载配置
	return conf.LoadFile(cm.configPath, cm.config)
}

// applyEnvOverrides 应用环境变量覆盖
func (cm *configManager) applyEnvOverrides() {
	// 应用环境变量覆盖
	if val := os.Getenv("GPX_CLIENT_SERVER_CONTROL_ADDR"); val != "" {
		cm.config.ServerControlAddr = val
	}

	if val := os.Getenv("GPX_CLIENT_SERVER_DATA_ADDR"); val != "" {
		cm.config.ServerDataAddr = val
	}

	if val := os.Getenv("GPX_CLIENT_AUTH_TOKEN"); val != "" {
		cm.config.AuthToken = val
	}

	if val := os.Getenv("GPX_CLIENT_CLIENT_ID"); val != "" {
		cm.config.ClientID = val
	}

	if val := os.Getenv("GPX_CLIENT_LOG_LEVEL"); val != "" {
		cm.config.LogLevel = val
	}
}
