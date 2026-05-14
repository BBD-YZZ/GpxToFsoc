package tenant

import (
	"errors"
	"sync"
	"time"
)

// TenantStorage 租户存储接口
type TenantStorage interface {
	Create(tenant *Tenant) error
	Get(id string) (*Tenant, error)
	Update(id string, tenant *Tenant) error
	Delete(id string) error
	List() ([]*Tenant, error)
}

// MemoryStorage 内存存储实现
type MemoryStorage struct {
	mu      sync.RWMutex
	tenants map[string]*Tenant
}

// NewMemoryStorage 创建内存存储
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		tenants: make(map[string]*Tenant),
	}
}

// Create 创建租户
func (ms *MemoryStorage) Create(tenant *Tenant) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	if _, exists := ms.tenants[tenant.ID]; exists {
		return errors.New("tenant already exists")
	}

	ms.tenants[tenant.ID] = tenant
	return nil
}

// Get 获取租户
func (ms *MemoryStorage) Get(id string) (*Tenant, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	tenant, exists := ms.tenants[id]
	if !exists {
		return nil, errors.New("tenant not found")
	}

	return tenant, nil
}

// Update 更新租户
func (ms *MemoryStorage) Update(id string, tenant *Tenant) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	existing, exists := ms.tenants[id]
	if !exists {
		return errors.New("tenant not found")
	}

	if tenant.Name != "" {
		existing.Name = tenant.Name
	}
	if tenant.Description != "" {
		existing.Description = tenant.Description
	}
	if tenant.Status != "" {
		existing.Status = tenant.Status
	}
	if tenant.Quota.MaxClients > 0 {
		existing.Quota.MaxClients = tenant.Quota.MaxClients
	}
	if tenant.Quota.MaxProxies > 0 {
		existing.Quota.MaxProxies = tenant.Quota.MaxProxies
	}
	if tenant.Quota.MaxConnections > 0 {
		existing.Quota.MaxConnections = tenant.Quota.MaxConnections
	}
	if tenant.Quota.MaxBandwidth > 0 {
		existing.Quota.MaxBandwidth = tenant.Quota.MaxBandwidth
	}

	existing.UpdatedAt = time.Now()
	return nil
}

// Delete 删除租户
func (ms *MemoryStorage) Delete(id string) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	if _, exists := ms.tenants[id]; !exists {
		return errors.New("tenant not found")
	}

	delete(ms.tenants, id)
	return nil
}

// List 列出所有租户
func (ms *MemoryStorage) List() ([]*Tenant, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	tenants := make([]*Tenant, 0, len(ms.tenants))
	for _, tenant := range ms.tenants {
		tenants = append(tenants, tenant)
	}

	return tenants, nil
}
