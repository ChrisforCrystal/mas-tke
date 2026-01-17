# MAS-TKE 架构设计文档

## 1. 系统概述 (System Overview)

`mas-tke` 是一个轻量级的多集群 Kubernetes 管理平台，旨在提供统一的控制平面来管理多个 Kubernetes 集群（涵盖 Kind、标准 K8s 以及未来的自定义 Agent 节点）。

其核心设计目标是：

1.  **统一入口**：通过单一的 Web Console 管理所有的基础设施。
2.  **透明代理**：通过 Manager 直接操作底层 K8s 资源，无需在客户端配置复杂的 kubeconfig。
3.  **可扩展性**：支持多种 Provider（目前支持 Kind，未来支持自定义 Agent 以实现 CRI/CNI/CSI）。

---

## 2. 核心组件 (Core Components)

系统由两大核心部分组成：**Manager (控制面)** 和 **Agent (数据面/计算节点)**。

### 2.1 Control Plane: Manager

Manager 是整个系统的大脑，负责元数据管理、API 转发和用户交互。

- **API Server (Gin Framework)**

  - 提供 RESTful API 供前端调用。
  - **Cluster Management**: 集群的注册、列表、删除。
  - **Reverse Proxy (/api/k8s/:cluster/\*path)**: 这里的核心魔法。它充当 HTTP 透明代理，将前端请求自动注入 Auth Token 和 TLS 证书，转发给目标 Kubernetes APIServer。这使得前端可以直接使用 K8s OpenAPI 规范操作资源。

- **Cluster Registry (In-Memory)**

  - 维护当前纳管的所有集群列表。
  - 存储集群的 `kubeconfig` 连接凭证。
  - 线程安全的读写操作。

- **Provider Layer**

  - **Kind Provider**: 专门适配 Kind (Kubernetes in Docker)。支持自动发现本地运行的 Kind 集群，以及通过代码直接调用 `kind` 命令行工具来创建与销毁集群。

- **Web Console (Frontend)**
  - 基于 React + Vite + TailwindCSS 构建的现代单页应用 (SPA)。
  - **Embed FS**: 编译时前端静态资源被直接嵌入 Go 二进制文件 (`web/embed.go`)，实现单文件分发，开箱即用。

### 2.2 Data Plane: Agent (规划中/开发中)

Agent 旨在运行在普通的 Linux 节点上，将其转化为可被 mas-tke 调度的计算节点。

- **Node Registration**: 启动时向 Manager 注册，汇报自身硬件资源 (CPU/RAM)。
- **Heartbeat**: 周期性发送心跳保活。
- **Runtime Manager**: 负责调用底层 CRI (如 containerd) 或直接实现简易容器运行时。
- **Network Manager**: 负责 CNI 插件的调用，为 Pod 分配 IP。
- **Storage Manager**: 负责 CSI 插件的调用，挂载存储卷。

---

## 3. 数据流 (Data Flow)

### 3.1 前端资源访问流 (Resource Access)

当用户在 Web Console 查看 "Pods" 时：

1.  **Browser**: 发起请求 `GET /api/k8s/my-cluster/api/v1/pods`。
2.  **Manager (Router)**: 匹配路由 `/api/k8s/:cluster/*path`，将请求交给 `proxyToK8S` Handler。
3.  **Manager (Registry)**: 根据 `my-cluster` 查找内存中的 `kubeconfig`。
4.  **Manager (Proxy)**:
    - 解析 `kubeconfig` 获取 K8s API 地址 (如 `https://127.0.0.1:6443`)。
    - 建立 TLS 连接 (使用 client-certificate 或 CA)。
    - 注入 `Authorization` Header (如有)。
    - 重写 URL 为 `/api/v1/pods`。
5.  **K8s APIServer**: 接收请求，鉴权通过，返回 Pod List JSON。
6.  **Browser**: 接收 JSON 并渲染表格。

### 3.2 集群生命周期流 (Cluster Lifecycle)

1.  **Create**: 用户点击 "Create Cluster" -> Manager 调用 `kind create cluster` -> 等待完成 -> 读取 kubeconfig -> 注册到 Registry。
2.  **Delete**: 用户点击 "Delete" -> Manager 调用 `kind delete cluster` -> 从 Registry 移除。
3.  **Auto-Discovery**: Manager 启动时 -> 扫描本地 `kind get clusters` -> 自动导入存在的集群。

---

## 4. 目录结构 (Directory Structure)

```text
mas-tke/
├── bin/                 # 编译产物 (manager, agent)
├── cmd/
│   ├── manager/         # Manager 入口 (控制面)
│   └── agent/           # Agent 入口 (数据面)
├── pkg/
│   ├── apiserver/       # HTTP API 与 Proxy 逻辑
│   ├── cluster/         # 集群对象定义与注册表
│   ├── provider/        # 异构集群适配 (Kind, etc)
│   ├── kubeclient/      # K8s 客户端构建器
│   └── agent/           # Agent 核心逻辑 (Runtime, Net, etc)
├── web/
│   ├── console/         # React 前端源码
│   └── embed.go         # 前端资源嵌入逻辑
└── go.mod
```
