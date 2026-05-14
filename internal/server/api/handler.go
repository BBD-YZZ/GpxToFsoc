package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gpxtofsoc/pkg/tenant"
)

// 租户管理API

// createTenantHandler 创建租户
func (s *Server) createTenantHandler(c *gin.Context) {
	var req struct {
		ID          string             `json:"id" binding:"required"`
		Name        string             `json:"name" binding:"required"`
		Description string             `json:"description"`
		Quota       tenant.TenantQuota `json:"quota"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenant := &tenant.Tenant{
		ID:          req.ID,
		Name:        req.Name,
		Description: req.Description,
		Status:      tenant.TenantStatusActive,
		Quota:       req.Quota,
		Config: tenant.TenantConfig{
			EnableTCPProxy:    true,
			EnableUDPProxy:    true,
			EnableSOCKS5Proxy: true,
			EnableHTTPProxy:   true,
		},
	}

	if err := s.tenantMgr.CreateTenant(tenant); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, tenant)
}

// listTenantsHandler 列出所有租户
func (s *Server) listTenantsHandler(c *gin.Context) {
	tenants := s.tenantMgr.ListTenants()
	c.JSON(http.StatusOK, gin.H{"data": tenants})
}

// getTenantHandler 获取租户详情
func (s *Server) getTenantHandler(c *gin.Context) {
	tenantID := c.Param("id")

	tenant, err := s.tenantMgr.GetTenant(tenantID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tenant)
}

// updateTenantHandler 更新租户
func (s *Server) updateTenantHandler(c *gin.Context) {
	tenantID := c.Param("id")

	var req struct {
		Name        string             `json:"name"`
		Description string             `json:"description"`
		Status      string             `json:"status"`
		Quota       tenant.TenantQuota `json:"quota"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	update := &tenant.Tenant{
		Name:        req.Name,
		Description: req.Description,
		Status:      tenant.TenantStatus(req.Status),
		Quota:       req.Quota,
	}

	if err := s.tenantMgr.UpdateTenant(tenantID, update); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "tenant updated successfully"})
}

// deleteTenantHandler 删除租户
func (s *Server) deleteTenantHandler(c *gin.Context) {
	tenantID := c.Param("id")

	if err := s.tenantMgr.DeleteTenant(tenantID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "tenant deleted successfully"})
}

// 客户端管理API

// listClientsHandler 列出所有客户端
func (s *Server) listClientsHandler(c *gin.Context) {
	clients := s.controller.GetClients()
	c.JSON(http.StatusOK, gin.H{"data": clients})
}

// getClientHandler 获取客户端详情
func (s *Server) getClientHandler(c *gin.Context) {
	clientID := c.Param("id")

	client := s.controller.GetClient(clientID)
	if client == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "client not found"})
		return
	}

	c.JSON(http.StatusOK, client)
}

// disconnectClientHandler 断开客户端连接
func (s *Server) disconnectClientHandler(c *gin.Context) {
	clientID := c.Param("id")

	if err := s.controller.DisconnectClient(clientID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "client disconnected successfully"})
}

// 代理管理API

// listProxiesHandler 列出所有代理
func (s *Server) listProxiesHandler(c *gin.Context) {
	proxies := s.controller.GetProxies()
	c.JSON(http.StatusOK, gin.H{"data": proxies})
}

// getProxyHandler 获取代理详情
func (s *Server) getProxyHandler(c *gin.Context) {
	proxyName := c.Param("name")

	proxy := s.controller.GetProxy(proxyName)
	if proxy == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "proxy not found"})
		return
	}

	c.JSON(http.StatusOK, proxy)
}

// registerProxyHandler 注册代理
func (s *Server) registerProxyHandler(c *gin.Context) {
	var req struct {
		Name       string `json:"name" binding:"required"`
		Type       string `json:"type" binding:"required"`
		ClientID   string `json:"client_id" binding:"required"`
		RemoteAddr string `json:"remote_addr"`
		LocalAddr  string `json:"local_addr"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: 调用controller注册代理
	c.JSON(http.StatusCreated, gin.H{"message": "proxy registered successfully"})
}

// unregisterProxyHandler 注销代理
func (s *Server) unregisterProxyHandler(c *gin.Context) {
	proxyName := c.Param("name")

	if err := s.controller.UnregisterProxy(proxyName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "proxy unregistered successfully"})
}

// 监控指标API

// getMetricsHandler 获取监控指标
func (s *Server) getMetricsHandler(c *gin.Context) {
	status := s.monitor.GetSystemStatus()
	c.JSON(http.StatusOK, status)
}
