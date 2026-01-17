package cluster

import (
	"fmt"
	"sync"
)

// ClusterStatus 表示集群的连接状态
type ClusterStatus string

const (
	ClusterStatusUnknown   ClusterStatus = "Unknown"
	ClusterStatusHealthy   ClusterStatus = "Healthy"
	ClusterStatusUnhealthy ClusterStatus = "Unhealthy"
)

// Cluster 定义了我们纳管的集群对象
type Cluster struct {
	Name       string        `json:"name"`
	KubeConfig []byte        `json:"-"` // KubeConfig 内容，不通过 JSON 暴露
	Status     ClusterStatus `json:"status"`
}

// Registry 是一个线程安全的集群注册表
type Registry struct {
	mu       sync.RWMutex
	clusters map[string]*Cluster
}

// NewRegistry 创建一个新的注册表
func NewRegistry() *Registry {
	return &Registry{
		clusters: make(map[string]*Cluster),
	}
}

// Add 注册一个新集群
func (r *Registry) Add(c *Cluster) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.clusters[c.Name] = c
}

// Get 获取指定名称的集群
func (r *Registry) Get(name string) (*Cluster, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.clusters[name]
	return c, ok
}

// List 返回所有已注册的集群
func (r *Registry) List() []*Cluster {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]*Cluster, 0, len(r.clusters))
	for _, c := range r.clusters {
		list = append(list, c)
	}
	return list
}

// Delete remove a cluster from registry
func (r *Registry) Delete(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.clusters, name)
}

// UpdateStatus 更新集群状态
func (r *Registry) UpdateStatus(name string, status ClusterStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.clusters[name]
	if !ok {
		return fmt.Errorf("cluster %s not found", name)
	}
	c.Status = status
	return nil
}
