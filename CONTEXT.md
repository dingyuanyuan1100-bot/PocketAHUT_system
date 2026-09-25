# Campus Backend Domain Glossary

## Core Concepts

- **SubSystem** - 外部校园系统（教务、宿舍、学习通等），持有用户凭证，由前端设备本地存储并通过请求头注入
- **Credential** - 子系统账号密码，前端 RSA 加密存储，后端私钥解密使用
- **Session** - 子系统登录后的会话状态（如 chaoxing 的各种 token），由各模块自行管理

## Modules

- **credential** - 凭证解析器，从请求上下文提取前端注入的子系统凭证
- **dpai** - 安工小智，AI 对话模块，通过 VPN 隧道访问外部 Dify API
- **chaoxing** - 学习通模块，处理作业、签到等
- **jwxt** - 教务系统模块，处理成绩、课表等
- **dorm** - 宿舍系统模块，处理晚寝签到等
- **user** - 用户模块，认证、资料、子系统绑定
