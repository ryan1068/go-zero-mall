# 拾光严选 · go-zero-demo

基于 go-zero 的商城示例：用户、商品、订单、媒体四个领域服务 + 网关 + Vue 3 前端。品牌 Slogan：把好物收进时光里。

## 服务

| 服务 | 端口 | 说明 |
|---|---|---|
| gateway | 8888 | 统一网关（JWT、日志） |
| user-api / user-rpc | 8000 / 9000 | 注册登录、地址 |
| order-api / order-rpc | 8001 / 9001 | 购物车、订单、售后 |
| product-api / product-rpc | 8002 / 9002 | 分类、商品、SKU |
| media-api | 8003 | 上传、读取、删除 |
| frontend | 8080 / 8081 | 8080 管理后台，8081 商城 |
| mysql / etcd | 33069 / 2379 | 数据库 / 注册发现 |

## 快速开始

```bash
cp .env.example .env                 # 设置 JWT_SECRET、MYSQL_ROOT_PASSWORD、REDIS_PASSWORD
docker compose up -d --build
```

访问：商城 <http://localhost:8081/mall>，后台 <http://localhost:8080/dashboard>，网关 <http://localhost:8888>。管理员账号 `admin / 123456`。

全新 MySQL 数据卷会自动执行 `init_*.sql`；已有数据卷需手动执行迁移：

```bash
export MYSQL_ROOT_PASSWORD="$(grep '^MYSQL_ROOT_PASSWORD=' .env | cut -d= -f2-)"
for f in deploy/sql/migrations/*.sql; do
  docker exec -i mysql mysql -uroot --default-character-set=utf8mb4 -p"$MYSQL_ROOT_PASSWORD" < "$f"
done
```

国内网络：基础镜像可从 `docker.1panel.live` / `docker.m.daocloud.io` 拉取后打回官方标签；Go、npm 构建已配置国内源。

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

## 数据库

| 数据库 | 表 |
|---|---|
| `looklook_usercenter` | `user`、`user_address`、`admin_audit_log` |
| `looklook_product` | `category`、`product`、`product_sku` |
| `looklook_order` | `cart_item`、`orders`、`order_item`、`payment_record`、`order_log`、`after_sale`、`refund_record` |

字符集统一 `utf8mb4`、排序规则 `utf8mb4_unicode_ci`。数据层统一使用 goctl 生成的 `internal/model` + go-zero `sqlx`，自定义查询写 `*_custom.go`；不启用 model cache。重新生成：`make gen-model`。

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
