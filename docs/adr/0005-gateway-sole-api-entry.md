# ADR 0005：gateway 作为 `/api/*` 唯一入口

- 状态：Accepted
- 日期：2026-12-18

## 背景

此前前端 nginx 按 `/api/user`、`/api/order`、`/api/product`、`/api/media` 直接把请求代理到四个 API，gateway 只把少数 HTTP 路径映射到 user/order/product 的 RPC，供独立调用方使用。对外存在两套入口，职责重叠；gateway 的 `/user/login` 还直达 user-rpc，绕过 user-api 的登录限流（见 ADR 0004）。

## 决策

1. **nginx 只代理 `/api/*` 到 gateway**
   - `app/frontend/nginx.conf`（Compose）和 `deploy/k8s/frontend-nginx.conf`（k8s）统一改为 `location /api/ → gateway:8888`，保留 `X-Real-IP`、`X-Forwarded-For`、`client_max_body_size 12m`。
2. **gateway 实现为 HTTP 反向代理**
   - 去掉 go-zero gRPC gateway 映射，改为 go-zero `rest` 服务 + `httputil.ReverseProxy`。
   - `/api/user/*` → user-api（去前缀），`/api/order/*` → order-api，`/api/product/*` → product-api，`/api/media/*` → media-api。
   - 兼容旧 gateway 路径：`/user/*`；`/order/create` → `/orders`、`/order/*`；`/product/categories` → `/categories`、`/product/products` → `/products`、`/product/*`。
   - 上游地址通过 `gateway.yaml` 的 `Upstreams` 配置；`Timeout: 60000`，`MaxBytes: 12582912`（与 nginx 12m 一致）。
   - 未知路径返回 `404 {"code":404,"msg":"资源不存在"}`；上游不可达返回 `502 {"code":502,"msg":"服务暂不可用"}`。
3. **鉴权与限流留在各 API**
   - gateway 透传 `Authorization` 等请求头，不重复解析 JWT；各 API 现有 JWT、管理员、登录限流中间件保持不变。
   - `/user/login`（旧 gateway 路径和 `/api/user/user/login`）现在都落到 user-api，受登录限流保护，ADR 0004 的该遗留风险随之消除。
4. **部署同步**
   - Compose 的 gateway 不再依赖 etcd，改为依赖四个 API；k8s 的 gateway 去掉无用的 `JWT_SECRET` 环境变量。gateway 最初保留 NodePort 兼容旧调用方，后由 ADR 0006 收紧为 ClusterIP。

## 后果

- 前端所有 API 流量经过 gateway，后续可在 gateway 统一加日志、限流、灰度等能力。
- 多一跳代理，需要保证 gateway 超时/请求体上限与 nginx 匹配。
- API 的 3 副本 + gateway 的 3 副本都参与请求链路；gateway 故障会直接影响前端 API。
- `smoke.sh` 默认改为经 `FRONTEND/api/{user,order,product,media}` 访问，即实际覆盖 gateway。

## 备选

- 把 API 业务逻辑全部改成 gRPC 再由 go-zero gateway 映射：改动面大，且 multipart 上传、分页等逻辑需重写。
- 只保留 nginx 直连 API：架构简单但入口不统一，gateway 继续边缘化。
