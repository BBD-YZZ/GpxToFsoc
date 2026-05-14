package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gpxtofsoc/internal/server/control"
	"gpxtofsoc/internal/server/monitor"
	"gpxtofsoc/pkg/tenant"
)

// Server API服务器
type Server struct {
	engine     *gin.Engine
	tenantMgr  *tenant.TenantManager
	controller control.Controller
	monitor    monitor.MonitorModule
}

// NewServer 创建API服务器
func NewServer(tenantMgr *tenant.TenantManager, controller control.Controller, monitor monitor.MonitorModule) *Server {
	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = nil
	s := &Server{
		engine:     gin.New(),
		tenantMgr:  tenantMgr,
		controller: controller,
		monitor:    monitor,
	}

	s.registerRoutes()
	return s
}

// registerRoutes 注册路由到全局ServeMux
func (s *Server) registerRoutes() {
	// 健康检查
	s.engine.GET("/health", s.healthCheckHandler)

	// 租户管理API
	tenantGroup := s.engine.Group("/api/v1/tenants")
	{
		tenantGroup.POST("", s.createTenantHandler)
		tenantGroup.GET("", s.listTenantsHandler)
		tenantGroup.GET("/:id", s.getTenantHandler)
		tenantGroup.PUT("/:id", s.updateTenantHandler)
		tenantGroup.DELETE("/:id", s.deleteTenantHandler)
	}

	// 客户端管理API
	clientGroup := s.engine.Group("/api/v1/clients")
	{
		clientGroup.GET("", s.listClientsHandler)
		clientGroup.GET("/:id", s.getClientHandler)
		clientGroup.POST("/:id/disconnect", s.disconnectClientHandler)
	}

	// 代理管理API
	proxyGroup := s.engine.Group("/api/v1/proxies")
	{
		proxyGroup.GET("", s.listProxiesHandler)
		proxyGroup.GET("/:name", s.getProxyHandler)
		proxyGroup.POST("", s.registerProxyHandler)
		proxyGroup.DELETE("/:name", s.unregisterProxyHandler)
	}

	// 监控指标API
	metricsGroup := s.engine.Group("/api/v1/metrics")
	{
		metricsGroup.GET("", s.getMetricsHandler)
	}

	// 将特定路径注册到全局HTTP ServeMux，避免覆盖监控模块的路由
	http.Handle("/health", s.engine)
	http.Handle("/api/v1/tenants", s.engine)
	http.Handle("/api/v1/tenants/", s.engine)
	http.Handle("/api/v1/clients", s.engine)
	http.Handle("/api/v1/clients/", s.engine)
	http.Handle("/api/v1/proxies", s.engine)
	http.Handle("/api/v1/proxies/", s.engine)
	http.Handle("/api/v1/metrics", s.engine)
}

// Start 启动服务器（注册到全局ServeMux，由监控模块的HTTP服务器统一提供服务）
func (s *Server) Start(addr string) error {
	// API路由已在registerRoutes中注册到全局ServeMux
	// 由监控模块的HTTP服务器统一处理，不需要启动独立服务器
	return nil
}

// Stop 停止服务器
func (s *Server) Stop() error {
	// 不需要特殊处理，由监控模块统一停止
	return nil
}

// healthCheckHandler 健康检查处理
func (s *Server) healthCheckHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "gpxtofsoc-api",
	})
}
