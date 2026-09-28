# AGENTS.md — Campus Backend

Go + Gin + GORM 校园服务后端，REST API，DDD 分层架构。

## Before you edit

1. `make test` 通过才可提交。测试基础设施见 `internal/testutil/`（DB 用 `go-sqlmock`，Redis 用 `miniredis`）。
2. 新模块要在 **`internal/composition/modules.go` 的 `Modules()`** 里登记，否则不会被装配。模块自身的装配逻辑写在 `internal/<module>/di.go`。
3. 外部系统密码经 AES 加密存储，密钥在 `config.database.sys_password_encrypt_key`，使用 `pkg/crypto` 加解密。

## DDD layering — per module under `internal/<module>/`

| Layer | 职责 | 依赖方向 |
|-------|------|----------|
| `interfaces/` | HTTP Handler、参数校验、路由；`provider.go` 是组合根，构造 repo 并注入 application | → application, storage |
| `application/` | 业务编排、事务协调 | → domain, infrastructure, storage, client |
| `domain/` | 实体、值对象、领域规则 | 无外部依赖 |
| `infrastructure/` | 外部系统适配（可选） | → client, storage |
| `di.go`（模块根） | 实现 `di.Module`，返回路由 `Registrant` | → di, interfaces, router |

**domain 层禁止 import `internal/client` 或 `storage/`**。其余依赖方向违反时应在编译/评审中拦下。

## 装配机制（重要）

装配分三层，**没有 `internal/di/provider.go`**：

1. `internal/di/` — 共享内核。`Context` 携带 `Repos`（`Repositories`）、`ClientFactory`、`Config` 等，以及**跨模块能力槽位**（`CasClient`/`VpnCasSvc`/`JwxtSvc`/`ElectricitySvc`）；`Init()` 先建共享内核（repos / logger / `CredResolver`），再按 `Modules()` 顺序遍历 `Module`，最后校验槽位已全部填充，缺失即启动失败。
2. `internal/composition/modules.go` — 生产模块清单 `Modules() []di.Module`。**新模块必须在这里登记。** 清单**顺序有语义**：提供方模块必须排在消费方之前（见该文件的分组注释），顺序错了会在启动期报「跨模块能力未装配」。
3. `internal/<module>/di.go` — 每模块的 `type Module struct{}` 实现。**模块自己构造自己的服务**（不是由中央函数构造），并把对外能力写进 `Context`：

```go
func (m Module) Register(ctx *di.Context) []router.Registrant {
    svc := someApp.NewService(ctx.Repos.Some, ctx.VpnCasSvc, ctx.Recorder)
    ctx.SomeSvc = svc                                    // 供其它模块消费（仅当确实有外部消费者）
    ctx.ProvideBinder(credential.SomeSysCode, someBinder{svc})  // 若该模块支持绑定
    return []router.Registrant{someIF.Provide(svc)}
}
```

**跨模块绑定能力**：`user` 模块对外提供统一的绑定入口，但绑定逻辑在各业务模块。各模块用 `ctx.ProvideBinder(credential.<X>SysCode, binder)` 登记，`user` 在 `Register` 里把 `ctx.Binders()` 整表交给 handler，请求期按 sysCode 查表。因此**支持绑定的模块必须排在 `user` 之前**。
> 登记键必须用 `internal/credential` 的 sysCode 常量：完备性靠常量而不是运行期断言——键写错只会在请求期变成 400「不支持的子系统」（原先的 `ctx.RequiredBinders` 无调用方，已删除）。

**单消费者能力不要放进 `Context`**：只被自己路由消费的服务直接 `someIF.Provide(svc)` 即可，不要新增槽位（例如邮箱验证码服务由 `user` 自行构造）。

启动：`cmd/server/main.go` → `di.Init(&di.Input{...}, composition.Modules()...)` → `router.SetRouter(server, app.Registrants, ...)`。

## Adding a module

1. 创建 `internal/<module>/{interfaces,application,domain}`（按需）。
2. `interfaces/provider.go`：`func Provide(svc ...) router.Registrant` —— 接已构造好的 service，装配 handler，返回 `RegisterRoutes(...)`。service 的构造属于 `di.go`。
3. `interfaces/router.go`：`func RegisterRoutes(...) router.Registrant`，在闭包里注册路由组。
4. 模块根 `di.go`：`type Module struct{}` + `Register(ctx *di.Context) []router.Registrant` —— **在这里构造本模块服务**；有外部消费者时写进 `Context` 槽位，支持绑定时 `ctx.ProvideBinder`。
5. 在 `internal/composition/modules.go` 的 `Modules()` 追加 `<module>.Module{}`，位置遵循该文件的分组与顺序规则。
6. 有持久化则在 `storage/database/migrate.go` 的 `migrateModels` 追加模型。

> 路由前缀由各模块的 `RegisterRoutes` 自行 `r.Group("/<prefix>")` 声明；`router/main.go` 的 SPA fallback 排除清单需手工同步新前缀。

## Error handling

使用 `pkg/apperror` 统一错误类型。Handler 层通过 `pkg/response` 返回错误，禁止直接 `c.JSON` 拼响应。

```go
response.Error(c, apperror.New(apperror.NotFound, "资源不存在"))
```

## Middleware

- **全局**（`cmd/server/main.go`）：`Recovery → CORS → Gzip → RequestID → PoweredBy → PerfMetrics`。
- **按路由组**（在各模块 `interfaces/router.go` 声明，不在全局）：受保护接口用 `middleware.APIRateLimit(), middleware.Auth()`；管理后台用 `middleware.AdminAuth()`。
- 限流配置在 `configs/config.toml` 的 `[rate_limit]`。

## VPN 与外部系统适配

- `internal/vpncas/` 只提供 VPN 协议内核（会话、Cookie 同步、代理重试）。`VpnSessionManager` / `VpnProxyService` 是其对外接口。
- 各外部系统的登录/请求编排属**消费者模块**，不要放进 `vpncas`。例：
  - 教务：`internal/jwxt/application/vpn_adapter.go`、`vpn_app_adapter.go`
  - 校园网：`internal/network/application/drcom_adapter.go`
- 依赖方向：消费者模块 → `vpncas`（单向）。`vpncas` 不得 import 任何业务模块。

## Storage patterns

- **DB repos**：`storage/database/<module>/`，一个 repo 对应一个 domain model，方法签名接收 `context.Context`。
- **Redis repos**：`storage/redis/<module>/`，用于缓存和分布式锁。
- **接口分离**：每个 repo 包导出 interface（`interfaces.go`），方便测试注入 mock。

## Testing

- 单元测试：`*_test.go` 与源文件同目录。
- DB mock：`go-sqlmock`；Redis mock：`miniredis/v2`。
- 路由集成测试：`httptest` + `gin.CreateTestContext`。
- 跨包共享的测试替身（如 VPN 网关 stub）建在业务模块自己的 `_test.go` 中，不要跨包复用未导出 helper。

## Configuration

配置文件 `configs/config.toml`，结构体定义在 `config/` 包。新增配置项：在 toml 加字段 → 在对应 config struct 加字段 → 在 `BuildSharedServices` 或模块 `Provide` 中注入。
