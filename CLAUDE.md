# go-zero-demo

go-zero 微服务商城：user（用户）、product（商品）、order（订单）、gateway（网关），前端 Vue3 + Element Plus。
开发流程见 `docs/DEVELOPMENT_PROCESS.md`，执行清单见 `.claude/skills/workflow/SKILL.md`。本文件只写技术约束。

## 开发流程（摘要）

- L1 直接改；L2 走计划 + 测试 + 自查；L3 先 spec。
- 每阶段 `make check`；环境可用时改完加 `make smoke`，部署/配置/路由改动或发布前必须跑；L3/高风险做独立 review。
- 关键决策写入 `docs/adr/`。

## 架构

```
app/user/     → 用户服务 (API + RPC)
app/product/  → 商品服务 (API + RPC)
app/order/    → 订单服务 (API + RPC)
app/gateway/  → 统一网关 (鉴权/日志)
app/frontend/ → Vue3 商城 + 管理后台
deploy/       → 部署脚本 + 数据库模型
```

## 常用命令

- 服务：`make run-*`；测试：`make test`；全量校验：`make check`
- 生成：`make gen-*-api` / `make gen-model`；前端：`cd app/frontend && npm run dev`
- 部署：`make compose-on/off` 与 `make k8s-start/stop`；两套环境端口冲突（8080/8081），不能同时启动
- 其余见 `Makefile` 与 `README.md`

## 项目铁律（Superpowers code-review 会据此检查）

- Go 代码一律按 go-zero 标准：优先使用 go-zero/goctl 提供的能力；go-zero 未提供时才自定义（详见 `app/CLAUDE.md`）
- 所有 error 必须处理，不能 `_` 忽略
- 不要在生成的 handler 中写业务逻辑，逻辑一律放 `internal/logic/`
- 用户输入必须校验
- 密码/密钥不能硬编码或打印到日志
- 数据库查询必须带索引条件，禁止 `SELECT *`
- Go 命名遵循官方规范，Vue 组件用 PascalCase
- 部署相关改动必须同时同步 `docker-compose.yml` 与 `deploy/k8s/`，两边保持一致
- 搜索/筛选表单与列表不要用原始 ID（用户 ID、操作人 ID、分类 ID 等），用名称、单号或状态

## Git Commit 规范

`<type>(<scope>): <subject>`，type 用 `feat|fix|refactor|docs|test|chore`。

示例：`feat(order): 新增订单创建接口` / `fix(user): 修复登录 token 过期`

分支：默认直接在 `main` 上开发并提交；L3 或高风险改动（数据迁移、大重构）才开分支，合入后删除。分支命名：`feat/<功能>`、`fix/<问题>`、`refactor/<模块>`

## 规则索引（按工作目录自动加载）

- `app/CLAUDE.md` — Go 后端：go-zero 用法、生成文件边界、logic 与测试要求
- `app/frontend/CLAUDE.md` — Vue3：组件、状态、请求、路由与样式
- `deploy/script/mysql/CLAUDE.md` — 数据库设计、索引、模型生成、迁移规范（**改 schema 前必读**）
- `docs/CLAUDE.md` — 文档位置、API 文档、注释规范
- `deploy/mcp-server-mysql/` — 上游 vendored 副本，不适用本项目规范；构建与用法见其 `README.md`

## 技术规范

子目录 `CLAUDE.md` 按工作目录自动加载：Go 后端 `app/`、Vue 前端 `app/frontend/`、数据库 `deploy/script/mysql/`、文档 `docs/`。