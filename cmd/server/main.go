package main

import (
	"flag"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gpxtofsoc/internal/server/api"
	"gpxtofsoc/internal/server/auth"
	"gpxtofsoc/internal/server/control"
	"gpxtofsoc/internal/server/data"
	"gpxtofsoc/internal/server/logger"
	"gpxtofsoc/internal/server/monitor"
	"gpxtofsoc/internal/server/proxy"
	"gpxtofsoc/pkg/alert"
	"gpxtofsoc/pkg/conf"
	"gpxtofsoc/pkg/tenant"
)

func main() {
	// 解析命令行参数
	configPath := flag.String("c", "", "Path to config file")
	flag.Parse()

	// 加载配置
	manager := conf.NewManager(*configPath)
	config, err := manager.LoadServerConfig()
	if err != nil {
		panic(err)
	}

	// 初始化日志模块
	log := logger.NewLogger(config)
	log.Info("Starting server", map[string]interface{}{
		"version":           "1.0.0",
		"control_bind_addr": config.ControlBindAddr,
		"data_bind_addr":    config.DataBindAddr,
		"metrics_bind_addr": config.MetricsBindAddr,
	})

	// 初始化认证模块
	_ = auth.NewAuthManager(&auth.AuthConfig{
		Enabled:     true,
		TokenAuth:   true,
		IPWhitelist: []string{},
		IPBlacklist: []string{},
		ProxyAuth:   false,
		ProxyUsers:  make(map[string]string),
	})

	// 初始化租户管理器
	tenantManager := tenant.NewTenantManager()
	// 创建默认租户
	defaultTenant := &tenant.Tenant{
		ID:          "default",
		Name:        "Default Tenant",
		Description: "Default system tenant",
		Status:      tenant.TenantStatusActive,
		Quota: tenant.TenantQuota{
			MaxClients:     100,
			MaxProxies:     500,
			MaxConnections: 10000,
			MaxBandwidth:   100, // MB/s
		},
		Config: tenant.TenantConfig{
			EnableTCPProxy:    true,
			EnableUDPProxy:    true,
			EnableSOCKS5Proxy: true,
			EnableHTTPProxy:   true,
		},
	}
	if err := tenantManager.CreateTenant(defaultTenant); err != nil {
		log.Warn("Failed to create default tenant", nil)
	}

	// 初始化告警管理器
	alertManager := alert.NewAlertManager()

	// 注册通知器
	if config.Alert.Enabled {
		registerNotifiers(alertManager, config, log)
		log.Info("Alert notifiers registered", map[string]interface{}{
			"email_enabled":    config.Alert.Email.Enabled,
			"dingtalk_enabled": config.Alert.DingTalk.Enabled,
			"webhook_enabled":  config.Alert.Webhook.Enabled,
		})
	}

	// 添加告警规则
	for _, ruleConfig := range config.Alert.Rules {
		if ruleConfig.Enabled {
			alertManager.AddRule(&alert.AlertRule{
				Name:        ruleConfig.Name,
				Description: ruleConfig.Description,
				Metric:      ruleConfig.Metric,
				Operator:    ruleConfig.Operator,
				Threshold:   ruleConfig.Threshold,
				Duration:    time.Duration(ruleConfig.Duration) * time.Millisecond,
				Enabled:     ruleConfig.Enabled,
				Severity:    alert.AlertSeverity(ruleConfig.Severity),
			})
		}
	}
	log.Info("Alert rules loaded", map[string]interface{}{
		"rules_count": len(config.Alert.Rules),
	})

	// 初始化控制模块
	controlModule := control.NewController(config)
	if err := controlModule.Start(); err != nil {
		log.Error("Failed to start control module", err, nil)
		os.Exit(1)
	}
	// log.Info("Control module started", map[string]interface{}{
	// 	"control_bind_addr": config.ControlBindAddr,
	// })

	// 初始化数据模块
	dataModule := data.NewDataModule(config, log)
	if err := dataModule.Start(); err != nil {
		log.Error("Failed to start data module", err, nil)
		os.Exit(1)
	}
	// log.Info("Data module started", map[string]interface{}{
	// 	"data_bind_addr": config.DataBindAddr,
	// })

	// 初始化监控模块
	monitorModule := monitor.NewMonitorModule(config, log)
	if err := monitorModule.Start(); err != nil {
		log.Error("Failed to start monitor module", err, nil)
		os.Exit(1)
	}
	log.Info("Monitor module started", map[string]interface{}{
		"metrics_bind_addr": config.MetricsBindAddr,
		"dashboard_url":     "http://" + config.MetricsBindAddr + "/dashboard",
		"metrics_url":       "http://" + config.MetricsBindAddr + "/metrics",
	})

	// 初始化代理模块
	proxyModule := proxy.NewProxyModule(config, controlModule, dataModule, log)
	if err := proxyModule.Start(); err != nil {
		log.Error("Failed to start proxy module", err, nil)
		os.Exit(1)
	}
	// log.Info("Proxy module started", nil)

	// 设置数据模块到控制模块
	controlModule.SetDataModule(dataModule)

	// 设置监控模块到控制模块
	controlModule.SetMonitor(monitorModule)

	// 设置代理模块到控制模块
	controlModule.SetProxyModule(proxyModule)

	// 设置监控模块到代理模块（用于记录请求统计）
	proxyModule.SetMonitor(monitorModule)

	// 设置告警管理器到监控模块（用于触发告警）
	monitorModule.SetAlertManager(alertManager)

	// 初始化API服务器
	apiServer := api.NewServer(tenantManager, controlModule, monitorModule)
	go func() {
		apiAddr := config.MetricsBindAddr
		log.Info("API server starting", map[string]interface{}{
			"api_bind_addr": apiAddr,
			"api_base_path": "/api/v1/",
		})
		if err := apiServer.Start(apiAddr); err != nil && err != http.ErrServerClosed {
			log.Error("Failed to start API server", err, nil)
			os.Exit(1)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	log.Info("Server started, waiting for interrupt signal, press Ctrl+C to exit", nil)
	<-quit

	log.Info("Shutting down server", nil)

	// 关闭API服务器
	if err := apiServer.Stop(); err != nil {
		log.Error("Failed to stop API server", err, nil)
	}

	// 关闭各模块
	if err := controlModule.Stop(); err != nil {
		log.Error("Failed to stop control module", err, nil)
	}

	if err := dataModule.Stop(); err != nil {
		log.Error("Failed to stop data module", err, nil)
	}

	if err := monitorModule.Stop(); err != nil {
		log.Error("Failed to stop monitor module", err, nil)
	}

	if err := proxyModule.Stop(); err != nil {
		log.Error("Failed to stop proxy module", err, nil)
	}

	log.Info("Server stopped", nil)
}

// registerNotifiers 注册告警通知器
func registerNotifiers(alertManager *alert.AlertManager, config *conf.ServerConfig, log logger.Logger) {
	// 注册邮件通知器
	if config.Alert.Email.Enabled {
		emailNotifier := alert.NewEmailNotifier(
			config.Alert.Email.SMTPHost,
			config.Alert.Email.SMTPPort,
			config.Alert.Email.Username,
			config.Alert.Email.Password,
			config.Alert.Email.From,
			config.Alert.Email.To,
		)
		alertManager.AddNotifier(emailNotifier)
		log.Info("Email notifier registered", map[string]interface{}{
			"smtp_host": config.Alert.Email.SMTPHost,
			"from":      config.Alert.Email.From,
			"to_count":  len(config.Alert.Email.To),
		})
	}

	// 注册钉钉通知器
	if config.Alert.DingTalk.Enabled {
		dingtalkNotifier := alert.NewDingTalkNotifier(config.Alert.DingTalk.WebhookURL)
		alertManager.AddNotifier(dingtalkNotifier)
		log.Info("DingTalk notifier registered", map[string]interface{}{
			"webhook_url": config.Alert.DingTalk.WebhookURL[:min(20, len(config.Alert.DingTalk.WebhookURL))] + "...",
		})
	}

	// 注册Webhook通知器
	if config.Alert.Webhook.Enabled {
		webhookNotifier := alert.NewWebhookNotifier(config.Alert.Webhook.URL, config.Alert.Webhook.Headers)
		alertManager.AddNotifier(webhookNotifier)
		log.Info("Webhook notifier registered", map[string]interface{}{
			"url": config.Alert.Webhook.URL[:min(20, len(config.Alert.Webhook.URL))] + "...",
		})
	}
}

// min 返回较小值
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
