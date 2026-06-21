# Campus Mini - 校园服务小程序

基于 uni-app (Vue 3 + TypeScript) 开发的校园服务小程序。

## 功能模块

- **用户管理**：登录、注册、账号绑定
- **教务系统**：课程表、成绩查询、考试安排
- **宿舍签到**：一键完成宿舍签到
- **电费查询**：查询房间剩余电量

## 技术栈

- uni-app (Vue 3)
- TypeScript
- Pinia (状态管理)
- Sass (样式)

## 开发

```bash
# 安装依赖
npm install

# 微信小程序
npm run dev:mp-weixin

# H5
npm run dev:h5

# Android App
npm run dev:app
```

## 配置

1. 修改 `src/api/request.ts` 中的 `BASE_URL` 为后端地址
2. 修改 `src/manifest.json` 中的 `mp-weixin.appid` 为微信小程序 AppID

## 目录结构

```
src/
├── api/              # API 接口
│   ├── types.ts      # TypeScript 类型定义
│   ├── request.ts    # uni.request 封装
│   ├── user.ts       # 用户相关 API
│   ├── dorm.ts       # 宿舍相关 API
│   ├── electricity.ts # 电费相关 API
│   └── jwxt.ts       # 教务相关 API
├── pages/            # 页面
│   ├── index/        # 首页
│   ├── login/        # 登录/注册
│   ├── jwxt/         # 教务系统
│   ├── dorm/         # 宿舍签到
│   ├── electricity/  # 电费查询
│   └── user/         # 用户中心
├── stores/           # Pinia 状态管理
├── static/           # 静态资源
├── App.vue           # 应用入口
├── main.ts           # 主入口
├── manifest.json     # 应用配置
└── pages.json        # 页面路由配置
```

## 后端 API

后端项目：[campus](../campus)

API 文档：后端 Swagger (`/docs/swagger.json`)
