# AGENTS.md — Campus Backend

Go + Gin + GORM 校园服务后端，REST API，DDD 分层架构。

## Before you edit

1. `make test` 通过才可提交。使用 `testutil/` 提供的 mock 基础设施。
2. 新模块必须在 `internal/di/` 完成装配，否则不会被路由和启动流程拾取。
3. 外部系统密码经 AES 加密存储，密钥在 `config.database.sys_password_encrypt_key`，使用 `pkg/crypto` 加解密。

## DDD layering — per module under `internal/<module>/`

| Layer | 职责 | 依赖方向 |
|-------|------|----------|
| `interfaces/` | HTTP Handler，参数校验，调用 application | → application |
| `application/` | 业务编排，事务协调 | → domain, infrastructure |
| `domain/` | 实体、值对象、领域规则 | 无外部依赖 |
| `infrastructure/` | 外部系统适配（可选） | → client, storage |

违反依赖方向 = 编译时应报错。domain 层禁止 import `internal/client` 或 `storage/`。

## Adding a module

1. 在 `internal/<module>/` 创建 `interfaces/` + `application/`（domain 按需）
2. Handler 函数签名：`func xxxHandler(svc *application.Service) gin.HandlerFunc`
3. 在 `internal/di/provider.go` 的 `Provide()` 中装配 repos → service → handler
4. 在 `router/main.go` 的路由注册中添加 `registrants = append(registrants, <module>Interfaces.RegisterRoutes)`
5. 在 `storage/database/migrate.go` 注册迁移

## Error handling

使用 `pkg/apperror` 统一错误类型。Handler 层通过 `pkg/response` 返回错误，禁止直接 `c.JSON` 拼响应。

```go
response.Error(c, apperror.New(apperror.NotFound, "资源不存在"))
```

## Middleware stack

请求经过顺序：`RequestID → Logger → CORS → RateLimit → Auth → Gzip → PerfMetrics`。

认证路由用 `auth.go`，管理后台路由用 `admin_auth.go`。限流配置在 `configs/config.toml` 的 `[rate_limit]`。

## Storage patterns

- **DB repos**：`storage/database/<module>/`，一个 repo 对应一个 domain model，方法签名接收 `context.Context`。
- **Redis repos**：`storage/redis/<module>/`，用于缓存和分布式锁。
- **接口分离**：每个 repo 包导出 interface（`interfaces.go`），方便测试注入 mock。

## Testing

- 单元测试：`*_test.go` 与源文件同目录
- DB mock：`go-sqlmock`，测试入口在 `testutil/`
- Redis mock：`miniredis/v2`
- 路由集成测试：直接用 `httptest` + `gin.CreateTestContext`

## Configuration

配置文件 `configs/config.toml`，结构体定义在 `config/` 包。新增配置项：在 toml 加字段 → 在 config struct 加对应字段 → 在 `di/provider.go` 中注入。
