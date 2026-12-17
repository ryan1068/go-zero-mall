# 拾光严选 · go-zero-mall

基于 go-zero 的商城示例：用户、商品、订单、媒体四个领域服务 + 网关 + Vue 3 前端。品牌 Slogan：把好物收进时光里。

## 技术栈

- **后端**：go-zero（REST / gRPC / gateway）、goctl、JWT、MySQL 8 + go-zero sqlx、Redis、etcd
- **可观测性**：Prometheus + Grafana 监控，Jaeger 链路追踪
- **部署**：Docker Compose；Kubernetes（k3d / k3s，无状态服务 3 副本 + PDB）
- **前端**：Vue 3 + TypeScript + Vite + Element Plus + Pinia，nginx 托管与反代

## 架构

```text
                 ┌──────────────┐
                 │    浏览器     │
                 └───┬──────┬───┘
           :8080 管理后台  :8081 商城
                     │      │
            ┌────────▼──────▼────────┐
            │        frontend        │  Vue3 + Element Plus（nginx）
            └───────────┬────────────┘
                        │ /api/*
                 ┌──────▼──────┐
                 │   gateway   │  :8888
                 └──────┬──────┘
        ┌──────────┬────┴─────┬──────────┐
        ▼          ▼          ▼          ▼
   ┌──────────┐┌──────────┐┌──────────┐┌──────────┐
   │ user-api ││order-api ││prod-api  ││media-api │
   │  :8000   ││  :8001   ││  :8002   ││  :8003   │
   └────┬─────┘└────┬─────┘└────┬─────┘└────┬─────┘
        ▼          ▼          ▼          ▼
   ┌──────────┐┌──────────┐┌──────────┐┌──────────┐
   │ user-rpc ││order-rpc ││prod-rpc  ││ uploads  │
   │  :9000   ││  :9001   ││  :9002   ││磁盘 / PVC│
   └────┬─────┘└────┬─────┘└────┬─────┘└──────────┘
        ▼          ▼          ▼
     user DB     order DB    product DB
     (MySQL)     (MySQL)     (MySQL)

基础设施：etcd :2379（RPC 服务发现）· redis :6379（缓存 / 登录限流）· mysql :33069
```

- 前端 `/api/*` 请求经 nginx 统一转发到 gateway，由 gateway 按前缀转发到各 API；API 不再由 nginx 直连。
- gateway 兼容旧路径（`/user/*`、`/order/*`、`/product/*`）转发到对应 API；JWT 校验和登录限流仍由各 API 中间件执行。
- 所有 RPC 注册到 etcd。
- order-rpc 下单时跨库读取用户地址快照、读取并扣减商品库存（与订单写入同一事务），属于已知架构债。

## 服务

| 服务 | 端口 | 说明 |
|---|---|---|
| gateway | 8888 | 统一入口网关（`/api/*` 路由、日志） |
| user-api / user-rpc | 8000 / 9000 | 注册登录、地址 |
| order-api / order-rpc | 8001 / 9001 | 购物车、订单、售后 |
| product-api / product-rpc | 8002 / 9002 | 分类、商品、SKU |
| media-api | 8003 | 上传、读取、删除 |
| frontend | 8080 / 8081 | 8080 管理后台，8081 商城 |
| mysql / redis / etcd | 33069 / 6379 / 2379 | 数据库 / 缓存 / 注册发现 |

## Kubernetes（k3d）

日常开发用 Compose；k8s 用于验证部署。两者 host 端口冲突，切换前先停另一套。

```bash
make k8s-up       # 创建集群（mall 命名空间）
make k8s-images   # 构建 9 个镜像并导入节点
make k8s-deploy   # 部署应用
make k8s-status   # 查看状态
make k8s-down     # 删除集群（会删 PVC）

make compose-off  # 停止 Compose 并禁止自启
make k8s-stop     # 停止 k8s，保留数据
make compose-on   # 切回 Compose
```

- 本地集群配置 `deploy/k8s/k3d-cluster.yaml`（8080/8081/8888）；服务器版用 `K3D_CONFIG=deploy/k8s/k3d-cluster.server.yaml`（28080/28081/28888），前端端口通过 `.env` 的 `VITE_ADMIN_PORT` / `VITE_MALL_PORT` 注入构建。
- 无状态服务 3 副本 + PDB；media-api 单副本（本机磁盘 RWO 卷）；MySQL/Redis/etcd 单副本。
- 对外只暴露前端与网关，API 为 ClusterIP；需要直连时用 `kubectl -n mall port-forward`。
- 决策记录见 `docs/adr/`。

## 开发

```bash
make check      # fmt-check + build + test + lint
make gen-check  # 生成代码漂移检查
make smoke      # 运行环境冒烟
make db-backup  # 备份数据库
```

- 流程：[docs/DEVELOPMENT_PROCESS.md](docs/DEVELOPMENT_PROCESS.md)
- 决策记录：[docs/adr/](docs/adr/)
- 模块规范见 `CLAUDE.md`

## 目录

```text
app/
├── gateway/     # 网关
├── user/        # 用户 api + rpc + model
├── order/       # 订单 api + rpc + model
├── product/     # 商品 api + rpc + model
├── media/       # 媒体 api
└── frontend/    # Vue3 商城 + 管理后台
pkg/             # JWT、错误码
deploy/          # SQL、k8s、Compose 部署脚本
```
