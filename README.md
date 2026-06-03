# Campus Server

校园服务后端系统

## 项目结构

```
campus-server
│
├── cmd/server          # 应用入口
├── configs            # 配置文件
├── docs               # 文档
├── internal            # 私有应用代码
│   ├── api             # API 层
│   │   ├── handler     # 请求处理器
│   │   ├── middleware  # 中间件
│   │   └── router      # 路由配置
│   ├── service         # 业务逻辑层
│   ├── repository      # 数据访问层
│   ├── model           # 数据模型
│   ├── adapter         # 外部系统适配器
│   │   ├── jw         # 教务系统
│   │   ├── fee        # 缴费系统
│   │   ├── dorm       # 宿舍管理
│   │   ├── express    # 快递服务
│   │   └── laundry    # 洗衣服务
│   ├── credential      # 凭证管理
│   ├── cache           # 缓存
│   ├── task            # 定时任务
│   └── event           # 事件处理
├── pkg                 # 公共库
├── scripts             # 脚本
└── deployments         # 部署配置
```

## 运行

```bash
go run cmd/server/main.go
```