# AGENTS.md — Campus Backend

Go + Gin + GORM 校园服务后端，REST API，DDD 分层架构。

## Before you edit

1. `make test` 通过才可提交。测试基础设施见 `internal/testutil/`（DB 用 `go-sqlmock`，Redis 用 `miniredis`）。
2. 新模块要在 **`internal/composition/modules.go` 的 `Modules()`** 里登记，否则不会被装配。模块自身的装配逻辑写在 `internal/<module>/di.go`。
3. 外部系统密码经 AES 加密存储，密钥在 `config.database.sys_password_encrypt_key`，使用 `pkg/crypto` 加解密。

## DDD layering — per module under `internal/<module>/`

| Layer | 职责 | 依赖方向 |
|-------|------|----------|
| `interfaces/` | HTTP Handler、参数校验、路由；需要组装 repo/service/handler 的模块在此放 `provider.go` 组合根 | → application, storage |
| `application/` | 业务编排、事务协调 | → domain, infrastructure, storage, client |
| `domain/` | 实体、值对象、领域规则 | 无外部依赖 |
| `infrastructure/` | 外部系统适配（可选） | → client, storage |
| `di.go`（模块根） | 实现 `di.Module`，返回路由 `Registrant` | → di, interfaces, router |

**domain 层禁止 import `internal/client` 或 `storage/`**。其余依赖方向违反时应在编译/评审中拦下。

## 装配机制（重要）

装配分三层，**没有 `internal/di/provider.go`**：

1. `internal/di/` — 共享内核。`Context` 携带 `Repos`（`Repositories`）、`Services`（`SharedServices`）、`ClientFactory`、`Config` 等；`Init()` 构造它们并遍历 `Module`。
2. `internal/composition/modules.go` — 生产模块清单 `Modules() []di.Module`。**新模块必须在这里登记。**
3. `internal/<module>/di.go` — 每模块的 `type Module struct{}` 实现：

```go
func (m Module) Register(ctx *di.Context) []router.Registrant {
    return []router.Registrant{
        someIF.Provide(ctx.Repos.Some, ctx.Services.Some),
    }
}
```

服务已由 `BuildSharedServices` 构造的模块没有可组装的依赖，`Register` 直接返回 `RegisterRoutes(NewHandler(ctx.Services.Some))`，不再放一层纯转发的 `Provide`。

启动：`cmd/server/main.go` → `di.Init(&di.Input{...}, composition.Modules()...)` → `router.SetRouter(server, app.Registrants, ...)`。

## Adding a module

1. 创建 `internal/<module>/{interfaces,application,domain}`（按需）。
2. 需要组装 repo→service→handler 时写 `interfaces/provider.go`：`func Provide(deps...) router.Registrant`，返回 `RegisterRoutes(...)`。服务已由 `BuildSharedServices` 构造时省略此文件，由 `di.go` 直接调用。
3. `interfaces/router.go`：`func RegisterRoutes(...) router.Registrant`，在闭包里注册路由组。
4. 模块根 `di.go`：`type Module struct{}` + `Register(ctx *di.Context) []router.Registrant`。
5. 在 `internal/composition/modules.go` 的 `Modules()` 追加 `<module>.Module{}`。
6. 有持久化则在 `storage/database/migrate.go` 的 `migrateModels` 追加模型。

> 路由前缀由各模块的 `RegisterRoutes` 自行 `r.Group("/<prefix>")` 声明。`router/main.go` 的 API/SPA 判定从路由表派生首段前缀，新增模块无需改 router。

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

### 子系统凭证（唯一入口 `credential.BoundSystem`）

带缓存凭证的外部系统一律经 `credential.BoundSystem` 获取会话，不要再手搓 `pkg/session.CredentialManager`。
它把四件事收敛在一处：token 缓存、**复用缓存前的绑定 authority 校验**、并发登录合并（singleflight）、失效重登。
消费模块只提供 sysCode、未绑定文案与 `LoginFunc`（怎么登录）。

```go
sys := credential.NewBoundSystem(credential.BoundSystemOptions{
    Resolver: credResolver, Tokens: extSysUserCache.TokenRepo{Inner: sysCredRepo},
    SysCode: extSysUserCache.DormSysCode, NotBoundMsg: notBoundDorm, Login: loginDorm,
})
```

- `Authorize` 仅当凭据的**授权来源不是本系统绑定**时才覆盖（例：电费凭据由智慧校园绑定授权，解绑智慧校园必须让电费 cookie 立即失效）。
- `EnsureOptions.Binding` 供调用方已在本次请求中取到绑定行时跳过重复查库（教务直连路径）；`EnsureOptions.Valid` 校验缓存内容（如 cookie 是否含会话字段），不可用时重登一次。
- `credential.Resolver.RequireBindingRow` 是「校验绑定并取回该行」的统一入口；未绑定报 NOT_BOUND，查询失败报 DB_ERROR。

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
