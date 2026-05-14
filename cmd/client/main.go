package main

import (
	"flag"
	"os"
	"os/signal"
	"syscall"

	"gpxtofsoc/internal/client/config"
	"gpxtofsoc/internal/client/control"
	"gpxtofsoc/internal/client/logger"
	"gpxtofsoc/internal/client/p2p"
	"gpxtofsoc/internal/client/proxy"
	"gpxtofsoc/pkg/conf"
)

func main() {
	// 解析命令行参数
	configPath := flag.String("c", "", "Path to config file")
	flag.Parse()

	// 加载配置
	manager := conf.NewManager(*configPath)
	clientConfig, err := manager.LoadClientConfig()
	if err != nil {
		panic(err)
	}

	// 初始化日志模块
	log := logger.NewLogger(clientConfig)
	log.Info("Starting client", map[string]interface{}{
		"version":             "1.0.0",
		"client_id":           clientConfig.ClientID,
		"server_control_addr": clientConfig.ServerControlAddr,
		"server_data_addr":    clientConfig.ServerDataAddr,
	})

	// 初始化配置模块
	configManager := config.NewConfigManager(*configPath, log)
	if err := configManager.Load(); err != nil {
		log.Error("Failed to load config", err, nil)
		os.Exit(1)
	}
	// log.Info("Config module initialized", nil)

	// 初始化控制模块
	controlModule := control.NewController(clientConfig, log)
	if err := controlModule.Start(); err != nil {
		log.Error("Failed to start control module", err, nil)
		os.Exit(1)
	}
	// log.Info("Control module started", map[string]interface{}{
	// 	"server_control_addr": clientConfig.ServerControlAddr,
	// })

	// 初始化P2P模块
	p2pModule := p2p.NewP2PManager(clientConfig, log, controlModule)
	if err := p2pModule.Start(); err != nil {
		log.Error("Failed to start P2P module", err, nil)
		os.Exit(1)
	}
	// log.Info("P2P module started", nil)

	// 初始化代理模块
	proxyModule := proxy.NewProxyManager(clientConfig, log, controlModule)
	if err := proxyModule.Start(); err != nil {
		log.Error("Failed to start proxy module", err, nil)
		os.Exit(1)
	}
	// log.Info("Proxy module started", map[string]interface{}{
	// 	"proxies": len(clientConfig.Proxies),
	// })

	// 启动配置热更新
	if err := configManager.Watch(); err != nil {
		log.Error("Failed to start config watcher", err, nil)
	}
	// log.Info("Config watcher started", nil)

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	log.Info("Client started, waiting for interrupt signal, press Ctrl+C to exit", nil)
	<-quit

	log.Info("Shutting down client", nil)

	// 关闭各模块
	if err := configManager.Close(); err != nil {
		log.Error("Failed to close config manager", err, nil)
	}

	if err := proxyModule.Stop(); err != nil {
		log.Error("Failed to stop proxy module", err, nil)
	}

	if err := p2pModule.Stop(); err != nil {
		log.Error("Failed to stop P2P module", err, nil)
	}

	if err := controlModule.Stop(); err != nil {
		log.Error("Failed to stop control module", err, nil)
	}

	log.Info("Client stopped", nil)
}
