# MAS-TKE 部署与使用指南 (Deployment Guide)

## 1. 环境准备 (Prerequisites)

在开始之前，请确保您的开发环境已安装以下工具：

- **Go** (>= 1.25): 用于编译后端。
- **Node.js** (>= 18) & **npm**: 用于构建前端。
- **Docker Desktop**: 用于运行 Kind 集群。
- **Kind**: Kubernetes in Docker。
  ```bash
  brew install kind
  ```

---

## 2. 编译与构建 (Build)

本项目采用前后端分离开发，但单体二进制分发的模式。

### 步骤 1: 构建前端 (Web Console)

```bash
cd web/console
npm install
npm run build
```

- 构建产物会生成在 `web/console/dist` 目录。
- `web/embed.go` 会在编译 Go 时自动将该目录下的文件嵌入到二进制中。

### 步骤 2: 构建后端 (Manager)

回到项目根目录：

```bash
cd ../..
go mod tidy
go build -o bin/manager ./cmd/manager
```

---

## 3. 运行 Manager (Running)

```bash
./bin/manager
```

启动后，Manager 会执行以下操作：

1.  **自动发现**: 扫描本地已存在的 Kind 集群并导入。
2.  **Web 服务**: 在 `http://localhost:8080` 启动 Web Console。

打开浏览器访问 `http://localhost:8080` 即可看到管理界面。

### 将本地其他集群导入 (可选)

Manager 默认只管理 Kind 集群。如果您想导入其他 kubeconfig，目前代码中可以通过启动参数指定：

```bash
./bin/manager --kubeconfig ~/.kube/config
```

---

## 4. 开发流程 (Development Workflow)

### 前端开发 (热更新)

如果您正在修改前端代码，建议独立运行前端开发服务器，而不是每次都编译 Go。

1.  启动 Go 后端 (充当 API Server):
    ```bash
    ./bin/manager
    ```
2.  另开一个终端，启动前端开发服务器 (Vite):
    ```bash
    cd web/console
    npm run dev
    ```
    访问 `http://localhost:5173`。

**注意**: 若要让前端开发服务器 (`localhost:5173`) 能访问到后端 (`localhost:8080`) 的 API，需配置 Vite 的 proxy (请检查 `vite.config.ts`)。

### 后端开发

修改 Go 代码后，需重新编译并重启：

```bash
go build -o bin/manager ./cmd/manager && ./bin/manager
```

---

## 5. 常见问题 (Troubleshooting)

- **Q: 为什么我看不到某些集群？**

  - A: 确保 `kind get clusters` 能列出它们。Manager 启动时只会扫描一次，若在运行期间创建的集群（非通过 UI 创建），需重启 Manager。

- **Q: 为什么我的浏览器提示证书错误？**

  - A: Mas-tke 的后端代理会自动处理 K8s 的 TLS 证书，浏览器端看到的只是普通的 HTTP 请求，不应看到 K8s 的证书错误。如果报错，请检查 Manager 日志中关于 `ToRESTConfig` 的错误信息。

- **Q: 怎么看 Agent？**
  - A: Agent 功能正在开发中。
