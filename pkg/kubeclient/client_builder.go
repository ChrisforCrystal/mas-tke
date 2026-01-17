package kubeclient

import (
	"fmt"
	"net/http"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// ClientBuilder 用于构建 Kubernetes 客户端
type ClientBuilder struct{}

// ToRESTConfig 将 KubeConfig 字节转换为 rest.Config
func (b *ClientBuilder) ToRESTConfig(kubeConfig []byte) (*rest.Config, error) {
	return clientcmd.RESTConfigFromKubeConfig(kubeConfig)
}

// NewTransport 创建用于代理的 HTTP Transport (处理 TLS/Cert 等)
func (b *ClientBuilder) NewTransport(config *rest.Config) (http.RoundTripper, error) {
	return rest.TransportFor(config)
}

// NewClientFromConfigBytes 根据 kubeconfig 的原始字节创建 Clientset
func (b *ClientBuilder) NewClientFromConfigBytes(kubeConfig []byte) (*kubernetes.Clientset, error) {
	config, err := b.ToRESTConfig(kubeConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to load rest config: %v", err)
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create clientset: %v", err)
	}

	return clientset, nil
}
