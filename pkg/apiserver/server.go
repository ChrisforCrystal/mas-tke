package apiserver

import (
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jiwn2/mas-tke/pkg/cluster"
	"github.com/jiwn2/mas-tke/pkg/kubeclient"
	"github.com/jiwn2/mas-tke/pkg/provider/kind"
)

// Server handles HTTP API requests.
type Server struct {
	router   *gin.Engine
	registry *cluster.Registry
	builder  *kubeclient.ClientBuilder
	uiFS     fs.FS
}

// NewServer creates a new API server.
func NewServer(registry *cluster.Registry, builder *kubeclient.ClientBuilder, uiFS fs.FS) *Server {
	s := &Server{
		router:   gin.Default(),
		registry: registry,
		builder:  builder,
		uiFS:     uiFS,
	}
	s.registerRoutes()
	return s
}

func (s *Server) registerRoutes() {
	api := s.router.Group("/api")
	{
		api.GET("/clusters", s.listClusters)
		api.POST("/clusters", s.createCluster)
		api.DELETE("/clusters/:name", s.deleteCluster)

		// K8S Proxy: /api/k8s/:cluster/*path
		// Example: /api/k8s/my-cluster/api/v1/namespaces
		api.Any("/k8s/:cluster/*path", s.proxyToK8S)
	}

	// Serve UI
	if s.uiFS != nil {
		s.router.NoRoute(func(c *gin.Context) {
			path := c.Request.URL.Path
			if strings.HasPrefix(path, "/api") {
				c.JSON(http.StatusNotFound, gin.H{"error": "API route not found"})
				return
			}

			// Serve static file
			c.FileFromFS(path, http.FS(s.uiFS))
		})
	}
}

// Run starts the HTTP server.
func (s *Server) Run(addr string) error {
	return s.router.Run(addr)
}

// Handler functions

func (s *Server) listClusters(c *gin.Context) {
	clusters := s.registry.List()
	c.JSON(http.StatusOK, clusters)
}

type CreateClusterRequest struct {
	Name     string `json:"name" binding:"required"`
	Provider string `json:"provider"` // e.g. "kind"
}

func (s *Server) createCluster(c *gin.Context) {
	var req CreateClusterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Provider == "kind" || req.Provider == "" {
		go func() {
			// Async creation
			kp := kind.NewProvider()
			config, err := kp.EnsureCluster(req.Name)
			if err != nil {
				fmt.Printf("Error creating cluster %s: %v\n", req.Name, err)
				return
			}
			s.registry.Add(&cluster.Cluster{
				Name:       req.Name,
				KubeConfig: config,
				Status:     cluster.ClusterStatusHealthy, // Optimistic
			})
		}()
		c.JSON(http.StatusAccepted, gin.H{"message": "Cluster creation started"})
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Unsupported provider"})
	}
}

func (s *Server) deleteCluster(c *gin.Context) {
	name := c.Param("name")

	// 1. Check if exists in registry
	if _, ok := s.registry.Get(name); !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "cluster not found"})
		return
	}

	// 2. Async Delete
	go func() {
		kp := kind.NewProvider()
		if err := kp.DeleteCluster(name); err != nil {
			fmt.Printf("Error deleting cluster %s: %v\n", name, err)
			return
		}
		s.registry.Delete(name)
	}()

	c.JSON(http.StatusAccepted, gin.H{"message": "Cluster deletion started"})
}

// proxyToK8S 是一个反向代理 Handler，用于将前端请求无缝转发给目标 K8s 集群。
// 它实现了 "前端 -> Manager -> K8s API Server" 的链路，并自动处理鉴权和 TLS 连接。
func (s *Server) proxyToK8S(c *gin.Context) {
	clusterName := c.Param("cluster") // URL中的集群名，如 "my-cluster"
	proxyPath := c.Param("path")      // 实际要访问的 K8s 路径，如 "/api/v1/pods"

	// 1. 获取集群信息
	// 从内存注册表中查找是否存在该集群
	cl, ok := s.registry.Get(clusterName)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "cluster not found"})
		return
	}

	// 2. 构建 REST 配置 (身份证)
	// 将存储的 kubeconfig 字节流解析为 Go 结构体，包含 Host 和证书信息
	restConfig, err := s.builder.ToRESTConfig(cl.KubeConfig)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid kubeconfig"})
		return
	}

	// 3. 设置反向代理 (Reverse Proxy)
	// 目标地址是 K8s API Server 的地址 (如 https://127.0.0.1:6443)
	target, _ := url.Parse(restConfig.Host)
	proxy := httputil.NewSingleHostReverseProxy(target)

	// 自定义 Director：用于修改请求头和路径
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)

		// [URL 重写]
		// 前端请求: /api/k8s/demo/api/v1/pods
		// 转发给K8s: /api/v1/pods
		req.URL.Path = proxyPath
		req.URL.RawPath = proxyPath // 重要：保留转义字符

		// [Token 注入]
		// 如果 kubeconfig 使用 Token 认证，这里自动带上 Authorization 头
		if restConfig.BearerToken != "" {
			req.Header.Set("Authorization", "Bearer "+restConfig.BearerToken)
		}
	}

	// 4. 自定义 Transport (TLS 通道)
	// 关键步骤：Kind/K8s 通常使用自签名证书 (mTLS)
	// 我们必须使用 restConfig 中的证书信息来建立安全的底层 TCP 连接
	transport, err := s.builder.NewTransport(restConfig)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create transport"})
		return
	}
	proxy.Transport = transport

	// 5. 执行代理
	// 发起请求并透传响应 (Status Code, Body, Headers) 回给前端
	proxy.ServeHTTP(c.Writer, c.Request)
}
