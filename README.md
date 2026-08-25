# Campus Backend

安徽工业大学校园服务后端，Go + Gin + GORM，提供 REST API 给前端小程序 / H5 / Android 客户端。

## 技术栈

| 组件 | 选型 |
|------|------|
| HTTP 框架 | Gin |
| ORM | GORM (PostgreSQL) |
| 缓存 | Redis |
| 认证 | JWT (HS256) |
| 外部系统客户端 | go-resty + PuerkitoBio/goquery |
| API 文档 | Swagger (Coco) |
| 定时任务 | golang.org/x/time/rate + 自建 scheduler |

## 快速开始

```bash
# 1. 复制配置
cp configs/config.toml.example configs/config.toml
cp configs/mail.toml.example configs/mail.toml
# 编辑 configs/config.toml 填入数据库、Redis、JWT 等配置

# 2. 启动
go run ./cmd/server
# 或
make run
```

启动后访问 http://localhost:3000/docs 查看 Swagger 文档。

## Makefile 常用命令

```bash
make run              # 编译并启动
make test             # 运行测试
make fmt              # 格式化代码
make build            # 编译后端二进制
make admin-build      # 构建管理后台前端
make build-all        # 全量构建
make clean            # 清理构建产物
```

## 项目结构

```
cmd/
├── server/               # 后端服务入口 & DI 装配
└── client_gateway/       # 客户端网关入口
internal/
├── <module>/             # 业务模块，遵循 DDD 分层：
│   ├── interfaces/       #   Handler（HTTP 入口）
│   ├── application/      #   Service（业务编排）
│   ├── domain/           #   Domain（实体 & 领域逻辑）
│   └── infrastructure/   #   Infrastructure（外部依赖实现）
├── client/               # 外部系统 HTTP 客户端（jwxt / dorm / electricity / chaoxing…）
├── di/                   # 依赖注入装配
└── shared/               # 跨模块共享代码
middleware/               # 中间件（auth / admin_auth / cors / gzip / ratelimit / perf_metrics）
pkg/                      # 通用库
├── apperror/             #   统一错误类型
├── crypto/               #   AES 加解密
├── gopool/               #   并发池
├── httputil/             #   HTTP 工具函数
├── jwt/                  #   JWT 签发 & 验证
├── logger/               #   结构化日志
├── response/             #   统一响应格式
├── ttlcache/             #   带 TTL 的内存缓存
└── …
router/                   # 路由注册
storage/
├── database/             # 数据库仓库（按模块拆分）
│   ├── migrate.go        #   迁移入口
│   └── <module>/         #   Model + Repository
└── redis/                # Redis 仓库（按模块拆分）
configs/                  # 配置文件（config.toml / mail.toml）
web/
├── admin/                # 管理后台前端（React + Vite）
└── status/               # 状态页前端
```

## 业务模块

| 模块 | 说明 |
|------|------|
| jwxt | 教务系统（课程表 / 成绩 / 考试 / 培养方案 / 教材） |
| dorm | 宿舍晚寝签到 |
| electricity | 电费查询 |
| laundry | 洗衣房 |
| library | 图书检索 |
| classroom | 空教室查询 |
| canteen | 食堂菜品 & 评论 |
| campusmap | 校园地图 & 路线规划 |
| campusinfo | 校园信息 |
| news | 校园新闻 |
| network | 校园网 |
| calendar | 校历 |
| chaoxing | 超星学习通 |
| user | 用户管理 & 认证 |
| notification | 消息通知 |
| credential | 外部系统凭证管理 |
| mail | 邮件服务 |
| status | 服务状态监控 |
| perf_metrics | 性能监控 |

## 配置说明

核心配置项在 `configs/config.toml`：

- **[app]** — 端口、日志目录、时区
- **[database]** — PostgreSQL DSN 连接池
- **[redis]** — Redis 连接串
- **[auth]** — JWT Secret + 管理员密钥
- **[client]** — 外部系统代理 & VPN 开关
- **[scheduler]** — 定时任务（空调低电量提醒等）
- **[wechat]** — 微信小程序 AppID / Secret
- **[campus_map]** — 地图路线引擎（disabled / tencent / astar）

## 测试

```bash
make test
# 或
go test ./...
```

测试使用 `testutil/` 提供的 mock 工具和 `go-sqlmock` / `miniredis`。
