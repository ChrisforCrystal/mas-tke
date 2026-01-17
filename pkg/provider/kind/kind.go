package kind

import (
	"fmt"
	"os/exec"
	"strings"
)

// Provider 用于管理 Kind 集群
type Provider struct{}

// NewProvider 创建一个新的 Kind Provider
func NewProvider() *Provider {
	return &Provider{}
}

// EnsureCluster 确保指定名称的 Kind 集群存在。如果不存在则创建。
// 返回集群的 KubeConfig 内容。
func (p *Provider) EnsureCluster(name string) ([]byte, error) {
	// 1. 检查是否存在
	if p.exists(name) {
		fmt.Printf("[KindProvider] Cluster '%s' already exists.\n", name)
		return p.getKubeConfig(name)
	}

	// 2. 创建集群
	fmt.Printf("[KindProvider] Creating cluster '%s' (this may take a minute)...\n", name)
	cmd := exec.Command("kind", "create", "cluster", "--name", name)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("failed to create kind cluster: %s, output: %s", err, string(out))
	}
	fmt.Printf("[KindProvider] Cluster '%s' created successfully.\n", name)

	return p.getKubeConfig(name)
}

func (p *Provider) exists(name string) bool {
	cmd := exec.Command("kind", "get", "clusters")
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	clusters := strings.Split(string(out), "\n")
	for _, c := range clusters {
		if strings.TrimSpace(c) == name {
			return true
		}
	}
	return false
}

// ListClusters 列出所有现有的 Kind 集群名称
func (p *Provider) ListClusters() ([]string, error) {
	cmd := exec.Command("kind", "get", "clusters")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var clusters []string
	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			clusters = append(clusters, strings.TrimSpace(line))
		}
	}
	return clusters, nil
}

func (p *Provider) getKubeConfig(name string) ([]byte, error) {
	cmd := exec.Command("kind", "get", "kubeconfig", "--name", name)
	return cmd.Output()
}

// DeleteCluster 删除指定名称的 Kind 集群
func (p *Provider) DeleteCluster(name string) error {
	fmt.Printf("[KindProvider] Deleting cluster '%s'...\n", name)
	cmd := exec.Command("kind", "delete", "cluster", "--name", name)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to delete kind cluster: %s, output: %s", err, string(out))
	}
	fmt.Printf("[KindProvider] Cluster '%s' deleted successfully.\n", name)
	return nil
}
