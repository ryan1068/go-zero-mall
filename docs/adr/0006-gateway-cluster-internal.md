# ADR 0006：gateway 收紧为集群内入口

- 状态：Accepted
- 日期：2026-12-18

## 背景

ADR 0005 让前端 `/api/*` 全部经 gateway 转发到各 API，但 gateway 仍通过 k8s NodePort（宿主机 28888）和 Compose 端口（8888）对外暴露。user-api 的登录限流优先信任 `X-Real-IP`，而 gateway 会透传该请求头；绕过 nginx 直连 gateway 时可以伪造 `X-Real-IP` 绕过限流。

## 决策

1. k8s 的 gateway Service 由 NodePort 改为 ClusterIP，删除 k3d 配置中的 gateway 宿主机端口映射（本地 8888、服务器 28888）。
2. Compose 的 gateway 去掉 `8888:8888` 宿主端口映射，仅在 `looklook_net` 内暴露 8888。
3. 对外唯一入口保持为 frontend 的 nginx（Compose 8080/8081，k8s 本地 8080/8081、服务器 28080/28081）。
4. 内部直连或调试使用 `kubectl -n mall port-forward` 或 `docker exec`。

## 后果

- 外部无法绕过 nginx 直连 gateway，`X-Real-IP` 只能由 nginx 按真实客户端地址覆盖，登录限流按真实 IP 生效。
- 旧的外部 gateway 调用方（`http://host:8888/user/login` 等）不再可用；如需对外提供 API，走前端 `/api/*` 或后续 Ingress。
- 现有服务器 k3d 集群的端口映射需要重建集群才会彻底移除，但 Service 改为 ClusterIP 后 28888 已无后端可用。

## 备选

- 让 gateway 覆盖 `X-Real-IP` 并仅信任受信代理：需要额外配置代理网段或共享密钥，复杂度更高。
