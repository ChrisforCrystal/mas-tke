---
name: TKE Development Skill
description: mas-tke 多集群管理平台开发指南。
---

# TKE 开发指南 (多集群版)

本 Skill 指导 Agent 开发 `mas-tke`，一个专注于**多集群管理**的控制面。

> [!IMPORTANT] > **语言规则**: 所有代码注释、文档、以及与用户的通过沟通必须使用 **简体中文 (Simplified Chinese)**。

## 1. 项目结构

- `cmd/manager`: 多集群管理器入口。
- `pkg/cluster`: 集群对象定义与注册表。
- `pkg/kubeclient`: K8S 客户端构建与连接逻辑。
- `pkg/provider`: 集群生命周期管理（创建/销毁）。
- `examples/`: 原型与示例代码。

## 2. 多集群核心概念

### Cluster 对象

代表一个被纳管的 Kubernetes 集群。
关键字段：

- `Name`: 唯一标识符。
- `KubeConfig`: 用于连接该集群的凭证 (Base64 或 路径)。
- `Status`: 连接状态 (Healthy/Unhealthy)。

### Kind Provider

我们主要使用 Kind (Kubernetes in Docker) 作为本地开发和测试环境。

- 代码位置: `pkg/provider/kind`
- 使用方式: `manager --create-kind-cluster my-cluster`
- 原理: 封装 `kind create cluster` 和 `kind get kubeconfig` 命令。

## 3. 常用依赖

- `k8s.io/client-go`: 连接 K8S 集群的核心库。
- `k8s.io/api`: K8S 资源定义 (Pod, Node 等)。

## 4. 开发工作流

- **依赖管理**: `go get k8s.io/client-go@latest k8s.io/api@latest`
- **运行**: `go run ./cmd/manager --kubeconfig ~/.kube/config`
- **测试创建**: `go run ./cmd/manager --create-kind-cluster test-1`
