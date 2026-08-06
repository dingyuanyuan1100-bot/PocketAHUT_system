# Campus Server

安徽工业大学校园服务后端系统

## 功能模块

| 模块 | 说明 |
|------|------|
| 教务系统 (jwxt) | 课程表查询、成绩查询、考试安排等 |
| 晚寝签到 (dorm) | 宿舍晚寝签到、签到记录查询 |
| 电费系统 (electricity) | 电费余额查询、缴费 |
| 快递服务 (express) | 快递查询、收发管理 |
| 洗衣服务 (laundry) | 洗衣房预约、设备状态 |
| 缴费系统 (fee) | 校园缴费服务 |

## 项目结构

```
campus
├── cmd/server/           # 应用入口与 DI 装配
├── internal/             # 领域模块（interfaces / application / domain / infrastructure）
│   ├── client/           # 外部系统 HTTP 客户端
│   ├── di/               # 依赖注入装配
│   └── <module>/         # 各业务模块（jwxt/dorm/electricity/chaoxing/canteen/...）
├── config/               # 配置加载
├── configs/              # 配置文件（config.toml）
├── middleware/           # 全局中间件（认证/限流/gzip/性能监控）
├── pkg/                  # 公共库（logger/jwt/httputil/apperror/gopool/...）
├── router/               # 路由注册
├── storage/              # 存储层（database / redis 仓库）
├── assets/               # 前端静态资源（go:embed）
├── web/                  # 前端构建产物源目录
├── docs/                 # Swagger 文档
└── Makefile
```

## 快速开始

### 环境要求

- Go 1.21+
- PostgreSQL 13+
- Redis 6.0+

### 配置

复制并编辑 `configs/config.toml`：

```toml
[app]
config_version = "1"      # 与程序要求的配置版本一致，否则拒绝启动
gin_mode = "release"      # 或 debug
port = 3000
log_dir = "./logs"
timezone = "Asia/Shanghai"

[database]
dsn = "host=localhost user=postgres password=xxx dbname=campus sslmode=disable"
max_idle_conns = 10
max_open_conns = 50
max_lifetime = 1800
sys_password_encrypt_key = "your_encrypt_key"   # 外部系统密码 AES 加密密钥

[redis]
conn_string = "redis://localhost:6379/0"
pool_size = 10

[auth]
jwt_secret = "your_jwt_secret"
admin_secret = "your_admin_secret"

# ... 其余模块（dorm/electricity/wechat/rate_limit/scheduler/perf_metrics 等）按需填写
```

### 运行

```bash
# 开发模式（debug=true 时自动生成 Swagger 文档，需要 swag 已安装）
go run ./cmd/server

# 编译运行
go build -o campus ./cmd/server
./campus
```

### API 文档

启动服务后访问：http://localhost:3000/docs

## 技术栈

- **框架**: Gin
- **ORM**: GORM（PostgreSQL 驱动）
- **文档**: Swagger (Coco)
- **缓存**: Redis
- **认证**: JWT（HS256）
