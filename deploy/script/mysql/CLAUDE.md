# 数据库设计规范

## 表设计

- 主键 `id BIGINT UNSIGNED AUTO_INCREMENT`；`created_at` + `updated_at` 必须；软删除用 `deleted_at DATETIME DEFAULT NULL`
- 引擎 InnoDB、字符集 utf8mb4；建表显式写 `COLLATE=utf8mb4_unicode_ci`（只写 `DEFAULT CHARSET=utf8mb4` 会落到 `utf8mb4_0900_ai_ci`，与库默认不一致）
- 字段必须有 COMMENT
- 索引：高频查询建索引，联合索引守最左前缀，唯一约束用 UNIQUE KEY；命名 `uk_xxx` / `idx_xxx`

## SQL 编写

- 禁止 `SELECT *`；软删除表必须带 `deleted_at IS NULL`
- 必须参数化查询，禁止拼接 SQL
- 大批量操作分批处理，单次不超过 1000 条

## Go 模型生成

- 统一用 `make gen-model`（表清单与忽略列已写在 Makefile 里）
- `xxxModel_gen.go` 自动生成勿手动改；`xxxModel.go` 是接口扩展点；`xxxModel_custom.go` 放自定义查询/软删除/事务方法
- 数据层必须 goctl model + `sqlx`，禁止 `database/sql`
- 不启用 model cache（order-rpc 跨库更新商品库存，缓存无法失效）
- 软删除、分页筛选、全文检索、跨库查询写在自定义方法里
- 事务用 `sqlx.SqlConn.TransactCtx`，业务回滚返回 `model.ErrAbortTransaction`
- 可空列由 goctl 生成 `sql.NullTime` / `sql.NullString`，使用时检查 `Valid`

## 迁移规范

- 所有 DDL 变更写 SQL 脚本，放在 `deploy/script/mysql/`
- 脚本命名：`V{版本号}__{描述}.sql`
- 变更必须可回滚
