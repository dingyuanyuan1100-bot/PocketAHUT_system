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
├── client/              # 外部系统客户端
│   ├── dorm_client.go       # 晚寝签到系统
│   ├── electricity_client.go # 电费系统
│   └── jwxt_client.go       # 教务系统
├── common/              # 公共工具
│   ├── constants.go         # 常量定义
│   ├── env.go               # 环境变量处理
│   ├── jwt.go               # JWT 认证
│   └── response.go          # 响应格式化
├── configs/             # 配置文件
├── controller/          # 控制器层
├── docs/                # Swagger 文档
├── logger/              # 日志模块
├── middleware/          # 中间件
├── model/               # 数据模型
├── router/              # 路由配置
├── service/             # 业务逻辑层
├── types/               # 类型定义
├── web/                 # 前端静态资源
├── main.go              # 应用入口
└── .env                 # 环境变量配置
```

## 快速开始

### 环境要求

- Go 1.21+
- MySQL 8.0+
- Redis 6.0+

### 配置

创建 `.env` 文件：

```env
# 服务配置
PORT=3000
DEBUG=true
VERSION=v1.0.0

# 数据库配置
SQL_DSN=root:password@tcp(localhost:3306)/campus?charset=utf8mb4&parseTime=True&loc=Local

# Redis 配置
REDIS_URL=redis://localhost:6379

# 电费系统公共账号
ELECTRICITY_USERNAME=your_username
ELECTRICITY_PASSWORD=your_password

# 晚寝签到任务ID
DORM_TASK_ID=your_task_id
```

### 运行

```bash
# 开发模式
go run main.go

# 编译运行
go build -o campus
./campus
```

### API 文档

启动服务后访问：http://localhost:3000/docs

## 技术栈

- **框架**: Gin
- **ORM**: GORM
- **文档**: Swagger (Coco)
- **缓存**: Redis
- **认证**: JWT