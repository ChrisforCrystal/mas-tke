package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jiwn2/mas-tke/pkg/apiserver"
	"github.com/jiwn2/mas-tke/pkg/cluster"
	"github.com/jiwn2/mas-tke/pkg/kubeclient"
	"github.com/jiwn2/mas-tke/pkg/provider/kind"
	"github.com/jiwn2/mas-tke/web"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func main() {
	kubeConfigPath := flag.String("kubeconfig", "", "Path to a kubeconfig file to import as a cluster")
	createKindCluster := flag.String("create-kind-cluster", "", "Name of a Kind cluster to create/ensure and import")
	flag.Parse()

	// Default: Do not load ~/.kube/config automatically to avoid "local-import" confusion
	// unless explicitly asked via flag.

	registry := cluster.NewRegistry()
	builder := &kubeclient.ClientBuilder{}

	// A. Auto-Discover & Create Kind Clusters
	kp := kind.NewProvider()

	// 1. If explicit creation requested
	if *createKindCluster != "" {
		config, err := kp.EnsureCluster(*createKindCluster)
		if err != nil {
			log.Fatalf("Failed to ensure kind cluster: %v", err)
		}
		registry.Add(&cluster.Cluster{
			Name:       *createKindCluster,
			KubeConfig: config,
			Status:     cluster.ClusterStatusUnknown,
		})
		fmt.Printf("Registered Kind cluster: %s\n", *createKindCluster)
	}

	// 2. Discover ALL existing Kind clusters
	existingClusters, _ := kp.ListClusters()
	for _, name := range existingClusters {
		// Skip if already registered (e.g. by create flag)
		if _, exists := registry.Get(name); exists {
			continue
		}
		
		config, err := kp.EnsureCluster(name) // EnsureCluster will just get config if exists
		if err != nil {
			log.Printf("Failed to import existing kind cluster %s: %v", name, err)
			continue
		}
		
		registry.Add(&cluster.Cluster{
			Name:       name,
			KubeConfig: config,
			Status:     cluster.ClusterStatusUnknown,
		})
		fmt.Printf("Auto-imported Kind cluster: %s\n", name)
	}

	// B. Handle Kubeconfig Import (if provided or defaulted)
	if *kubeConfigPath != "" {
		data, err := os.ReadFile(*kubeConfigPath)
		if err != nil {
			log.Printf("Warning: Failed to read kubeconfig at %s: %v. Starting with empty registry.", *kubeConfigPath, err)
		} else {
			c := &cluster.Cluster{
				Name:       "local-import",
				KubeConfig: data,
				Status:     cluster.ClusterStatusUnknown,
			}
			registry.Add(c)
			fmt.Printf("Registered cluster: %s (from %s)\n", c.Name, *kubeConfigPath)
		}
	}

	// 1. 初始化并启动 API Server
	uiFS, _ := web.GetUIAssets() // Ignore error, if fails UI just won't show
	server := apiserver.NewServer(registry, builder, uiFS)
	go func() {
		fmt.Println("Starting web console at http://localhost:8080")
		if err := server.Run(":8080"); err != nil {
			log.Fatalf("Failed to start API server: %v", err)
		}
	}()

	// 2. 启动控制循环 (Health Check Loop)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go runHealthCheckLoop(ctx, registry, builder)

	// Block forever
	select {}
}

func runHealthCheckLoop(ctx context.Context, r *cluster.Registry, builder *kubeclient.ClientBuilder) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			clusters := r.List()
			fmt.Printf("--- Health Check Loop (%d clusters) ---\n", len(clusters))
			for _, c := range clusters {
				checkClusterHealth(ctx, c, r, builder)
			}
		}
	}
}

func checkClusterHealth(ctx context.Context, c *cluster.Cluster, r *cluster.Registry, builder *kubeclient.ClientBuilder) {
	client, err := builder.NewClientFromConfigBytes(c.KubeConfig)
	if err != nil {
		log.Printf("[%s] Failed to build client: %v", c.Name, err)
		r.UpdateStatus(c.Name, cluster.ClusterStatusUnhealthy)
		return
	}

	// Ping: List Nodes (Limit 1) just to check connectivity
	nodes, err := client.CoreV1().Nodes().List(ctx, metav1.ListOptions{Limit: 1})
	if err != nil {
		log.Printf("[%s] Connectivity check failed: %v", c.Name, err)
		r.UpdateStatus(c.Name, cluster.ClusterStatusUnhealthy)
		return
	}

	// If successful
	msg := fmt.Sprintf("[%s] Healthy! Found %d nodes (showing first page).", c.Name, len(nodes.Items))
	if len(nodes.Items) > 0 {
		msg += fmt.Sprintf(" First node: %s", nodes.Items[0].Name)
	}
	log.Println(msg)
	r.UpdateStatus(c.Name, cluster.ClusterStatusHealthy)
}
