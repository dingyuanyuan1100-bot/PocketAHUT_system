# CONTEXT.md — 领域词汇

本文件记录 load-bearing 的领域概念与它们对应的代码位置，供人和 agent 导航。
新增概念时只记「名字 → 含义 → 代码位置」，不写实现说明。

## 外部子系统

| 领域名 | sysCode | 代码位置 |
|--------|---------|----------|
| 智慧校园 | `vpncas` | `internal/vpncas/`（VPN 协议内核 + CAS 登录） |
| 教务 | `jwxt` | `internal/jwxt/` |
| 晚寝签到 | `dorm` | `internal/dorm/` |
| 电费 | `electricity` | `internal/electricity/` |
| 学习通 | `chaoxing` | `internal/chaoxing/` |
| 校园网（Dr.COM） | `drcom` | `internal/network/` |
| 88 智慧校园门户 | `wise` | `internal/wise/` |
| 安工小智（AI 对话） | — | `internal/dpai/` |

sysCode 常量的唯一来源：`storage/redis/extsysuser`（`AllSysCodes()` 是登记表）。

## 凭证词汇

- **绑定（binding）** — 用户在某个子系统上的账号密码，加密存于 `sys_user`（`user_id`, `sys_code` 唯一）。
  代码：`credential.Resolver`（解析/加密/保存）。
- **子系统凭证（sys_cred）** — 上游会话（cookie / token）的 Redis 缓存槽位，key 为 `sys_cred:<userID>`，
  按 sysCode 分字段。代码：`storage/redis/extsysuser`。
- **授权来源（authority）** — 允许复用某系统缓存凭证的那个绑定。
  多数系统是本系统绑定（绑定删除 → 缓存立即失效）；**例外：电费的授权来源是智慧校园绑定**，
  因为电费走 CAS 免密、没有独立的绑定行。代码：`credential.BoundSystemOptions.Authorize`。
- **缓存只是性能层（cache is a perf layer）** — Redis 里的凭证不算授权；复用前必须确认绑定仍存在。
  不变量由 `credential.BoundSystem` 统一持有，业务模块不重复实现。
- **重登（relogin）** — 会话失效时用绑定账号密码重新建立上游会话，并回写缓存。

## 结果语义

- **effect-unknown** — mutation 已发出但无法证明是否落到上游。代码：`pkg/operationoutcome`。
  典型来源：建单响应缺订单号、连接在响应前断开。
- **partial result** — 上游部分失败但仍返回可用数据；handler 用
  `response.FailUpstreamData` / `response.FailWithErrorData` 把数据一并带回前端。
