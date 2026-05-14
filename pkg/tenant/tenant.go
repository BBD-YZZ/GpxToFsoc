package tenant

import (
	"errors"
	"sync"
	"time"
)

// Tenant 租户模型
type Tenant struct {
	ID                string            `json:"id"`
	Name              string            `json:"name"`
	Description       string            `json:"description"`
	Status            TenantStatus      `json:"status"`
	Quota             TenantQuota       `json:"quota"`
	Config            TenantConfig      `json:"config"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}

// TenantStatus 租户状态
type TenantStatus string

const (
	TenantStatusActive   TenantStatus = "active"
	TenantStatusInactive TenantStatus = "inactive"
	TenantStatusSuspended TenantStatus = "suspended"
)

// TenantQuota 租户配额
type TenantQuota struct {
	MaxClients      int `json:"max_clients"`
	MaxProxies      int `json:"max_proxies"`
	MaxConnections  int `json:"max_connections"`
	MaxBandwidth    int `json:"max_bandwidth"` // MB/s
}

// TenantConfig 租户配置
type TenantConfig struct {
	EnableTCPProxy    bool `json:"enable_tcp_proxy"`
	EnableUDPProxy    bool `json:"enable_udp_proxy"`
	EnableSOCKS5Proxy bool `json:"enable_socks5_proxy"`
	EnableHTTPProxy   bool `json:"enable_http_proxy"`
}

// TenantManager 租户管理器
type TenantManager struct {
	mu      sync.RWMutex
	tenants map[string]*Tenant
}

// NewTenantManager 创建租户管理器
func NewTenantManager() *TenantManager {
	return &TenantManager{
		tenants: make(map[string]*Tenant),
	}
}

// CreateTenant 创建租户
func (tm *TenantManager) CreateTenant(tenant *Tenant) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if tenant.ID == "" {
		return errors.New("tenant ID is required")
	}

	if _, exists := tm.tenants[tenant.ID]; exists {
		return errors.New("tenant already exists")
	}

	tenant.CreatedAt = time.Now()
	tenant.UpdatedAt = time.Now()

	tm.tenants[tenant.ID] = tenant
	return nil
}

// GetTenant 获取租户
func (tm *TenantManager) GetTenant(tenantID string) (*Tenant, error) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	tenant, exists := tm.tenants[tenantID]
	if !exists {
		return nil, errors.New("tenant not found")
	}

	return tenant, nil
}

// UpdateTenant 更新租户
func (tm *TenantManager) UpdateTenant(tenantID string, updates *Tenant) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	tenant, exists := tm.tenants[tenantID]
	if !exists {
		return errors.New("tenant not found")
	}

	if updates.Name != "" {
		tenant.Name = updates.Name
	}
	if updates.Description != "" {
		tenant.Description = updates.Description
	}
	if updates.Status != "" {
		tenant.Status = updates.Status
	}
	if updates.Quota.MaxClients > 0 {
		tenant.Quota.MaxClients = updates.Quota.MaxClients
	}
	if updates.Quota.MaxProxies > 0 {
		tenant.Quota.MaxProxies = updates.Quota.MaxProxies
	}
	if updates.Quota.MaxConnections > 0 {
		tenant.Quota.MaxConnections = updates.Quota.MaxConnections
	}
	if updates.Quota.MaxBandwidth > 0 {
		tenant.Quota.MaxBandwidth = updates.Quota.MaxBandwidth
	}

	tenant.UpdatedAt = time.Now()
	return nil
}

// DeleteTenant 删除租户
func (tm *TenantManager) DeleteTenant(tenantID string) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if _, exists := tm.tenants[tenantID]; !exists {
		return errors.New("tenant not found")
	}

	delete(tm.tenants, tenantID)
	return nil
}

// ListTenants 列出所有租户
func (tm *TenantManager) ListTenants() []*Tenant {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	tenants := make([]*Tenant, 0, len(tm.tenants))
	for _, tenant := range tm.tenants {
		tenants = append(tenants, tenant)
	}

	return tenants
}

// CheckQuota 检查配额
func (tm *TenantManager) CheckQuota(tenantID string, quotaType QuotaType, currentUsage int) (bool, error) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	tenant, exists := tm.tenants[tenantID]
	if !exists {
		return false, errors.New("tenant not found")
	}

	if tenant.Status != TenantStatusActive {
		return false, errors.New("tenant is not active")
	}

	switch quotaType {
	case QuotaClients:
		return currentUsage < tenant.Quota.MaxClients, nil
	case QuotaProxies:
		return currentUsage < tenant.Quota.MaxProxies, nil
	case QuotaConnections:
		return currentUsage < tenant.Quota.MaxConnections, nil
	default:
		return false, errors.New("unknown quota type")
	}
}

// QuotaType 配额类型
type QuotaType string

const (
	QuotaClients     QuotaType = "clients"
	QuotaProxies     QuotaType = "proxies"
	QuotaConnections QuotaType = "connections"
)