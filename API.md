# AHUT Campus API 文档

> 自动生成自 Swagger 注解，基于 `swag init` 生成的 `swagger.json`

## 查看交互式 API 文档（Swagger UI）

### 方式一：在线查看（推荐）

1. 打开浏览器访问 [https://editor.swagger.io](https://editor.swagger.io)
2. 点击左上角 **File** → **Import File**
3. 选择项目中的 `docs/swagger.json` 文件

导入后即可在页面上交互式浏览所有接口，支持展开查看参数、响应结构，并可点击 "Try it out" 直接发起请求测试。

### 方式二：后端启动后访问

1. 确保 PostgreSQL 和 Redis 已启动
2. 复制配置文件：`cp configs/config.toml.example configs/config.toml`
3. 编辑 `configs/config.toml`，将 `debug` 设为 `true`，并填入数据库和 Redis 连接信息
4. 启动后端：`go run main.go`
5. 浏览器访问 `http://localhost:3000/docs/`

---

## 基础信息

- **Base URL**: `/api/v1`
- **认证方式**: JWT Bearer Token（通过 `Authorization` header 传递）
- **管理员认证**: 需要管理员角色的 JWT Token

## 通用响应格式

所有接口返回统一的 JSON 结构：

```json
{
    "code": 0,       // 业务状态码，0 表示成功
    "message": "ok", // 提示信息
    "data": {}       // 返回数据，具体结构见各接口
}
```

## 目录

- [用户](#用户)
- [邮箱验证](#邮箱验证)
- [宿舍](#宿舍)
- [电费](#电费)
- [教务系统](#教务系统)
- [空教室](#空教室)
- [新闻](#新闻)
- [食堂](#食堂)
- [食堂管理](#食堂管理)
- [通知公告](#通知公告)
- [监控统计](#监控统计)
- [打分排行](#打分排行)
- [洗衣机](#洗衣机)

---

## 用户

### GET `/user/info`

**获取用户信息**

获取当前登录用户的详细信息

**认证**: 🔑 需要登录

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `created_at` | integer |  |
| `email` | string |  |
| `has_password` | boolean |  |
| `id` | integer |  |
| `last_login_at` | integer |  |
| `qq_number` | string |  |
| `student_id` | string |  |
| `username` | string |  |
| `wechat_id` | string |  |


### POST `/user/login`

**用户登录**

用户登录获取 token

**认证**: 🌐 公开接口

**请求体**:

| 字段 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| `password` | string | 是 |  |
| `username` | string | 是 |  |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `token` | string |  |
| `user_info` | `types.UserVO` |  |


### POST `/user/logout`

**用户退出登录**

用户退出登录（客户端删除 token 即可）

**认证**: 🔑 需要登录


### PUT `/user/password`

**修改密码**

修改登录密码，微信用户首次设置密码可不传 old_password

**认证**: 🔑 需要登录

**请求体**:

| 字段 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| `new_password` | string | 是 |  |
| `old_password` | string | 否 |  |


### PUT `/user/profile`

**更新用户资料**

更新当前登录用户的个人资料（如QQ号）

**认证**: 🔑 需要登录

**请求体**:

| 字段 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| `qq_number` | string | 否 |  |
| `username` | string | 否 |  |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `created_at` | integer |  |
| `email` | string |  |
| `has_password` | boolean |  |
| `id` | integer |  |
| `last_login_at` | integer |  |
| `qq_number` | string |  |
| `student_id` | string |  |
| `username` | string |  |
| `wechat_id` | string |  |


### POST `/user/register`

**用户注册**

注册新用户账号

**认证**: 🌐 公开接口

**请求体**:

| 字段 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| `email` | string | 是 |  |
| `password` | string | 是 |  |
| `username` | string | 是 |  |
| `verify_code` | string | 是 |  |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `created_at` | integer |  |
| `email` | string |  |
| `has_password` | boolean |  |
| `id` | integer |  |
| `last_login_at` | integer |  |
| `qq_number` | string |  |
| `student_id` | string |  |
| `username` | string |  |
| `wechat_id` | string |  |


### POST `/user/sys/bind`

**绑定系统**

绑定第三方系统账号

**认证**: 🔑 需要登录

**请求体**:

| 字段 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| `account` | string | 是 |  |
| `password` | string | 是 |  |
| `sys_code` | string | 是 |  |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `bind_time` | integer |  |
| `nick_name` | string |  |
| `sys_code` | string |  |
| `username` | string |  |


### GET `/user/sys/list`

**获取系统列表**

获取用户已绑定的系统列表

**认证**: 🔑 需要登录


### GET `/user/sys/status`

**获取系统状态**

获取指定系统的绑定状态

**认证**: 🔑 需要登录

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `sys_code` | query | `string` | 是 | 系统代码 |


### POST `/user/sys/unbind`

**系统解绑**

解绑第三方系统账号

**认证**: 🔑 需要登录

**请求体**:

| 字段 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| `sys_code` | string | 是 |  |


### POST `/user/wechat/bind`

**绑定微信**

已有用户绑定微信账号

**认证**: 🔑 需要登录

**请求体**:

| 字段 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| `code` | string | 是 |  |


### POST `/user/wechat/login`

**微信登录**

通过微信小程序 code 自动登录

**认证**: 🌐 公开接口

**请求体**:

| 字段 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| `code` | string | 是 |  |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `is_new` | boolean |  |
| `token` | string |  |
| `user_info` | `types.UserVO` |  |


---

## 邮箱验证

### POST `/auth/email-verification-codes`

**向指定邮箱发送验证码**

向未注册或待注册的邮箱地址直接发送验证码，供注册流程内部校验使用

**认证**: 🌐 公开接口

**请求体**:

| 字段 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| `email` | string | 是 |  |


### POST `/user/email-verification-codes`

**发送当前用户邮箱验证码**

向当前登录用户已绑定邮箱发送验证码

**认证**: 🔑 需要登录


---

## 宿舍

### POST `/dorm/bind`

**绑定宿舍**

绑定宿舍信息用于电费查询

**认证**: 🔑 需要登录

**请求体**:

| 字段 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| `ld_id` | string | 是 | 楼栋ID |
| `room_no` | string | 是 | 房间号（3位数字） |
| `xiaoqu` | string | 是 | 校区代码 |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `ld_id` | string | 楼栋ID |
| `room_no` | string | 房间号 |
| `xiaoqu` | string | 校区代码 |


### GET `/dorm/binding`

**获取宿舍绑定**

获取当前用户绑定的宿舍信息

**认证**: 🔑 需要登录

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `ld_id` | string | 楼栋ID |
| `room_no` | string | 房间号 |
| `xiaoqu` | string | 校区代码 |


### DELETE `/dorm/binding`

**删除宿舍绑定**

删除当前用户的宿舍绑定信息

**认证**: 🔑 需要登录


### POST `/dorm/sign`

**执行宿舍签到**

执行宿舍签到，自动获取任务信息并完成签到

**认证**: 🔑 需要登录


### GET `/dorm/task`

**获取宿舍任务信息**

获取宿舍签到任务的详细信息

**认证**: 🔑 需要登录

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `bedId` | string | 床位ID |
| `dormId` | string | 楼栋ID |
| `dormName` | string | 楼栋名称 |
| `dormNo` | string | 楼栋编号 |
| `locationLat` | string | 纬度 |
| `locationLng` | string | 经度 |
| `roomId` | string | 房间ID |
| `roomNo` | string | 房间号 |
| `userId` | string | 用户ID |


---

## 电费

### GET `/electricity/balance`

**查询电费余额**

根据用户绑定的宿舍查询空调和房间的剩余电量

**认证**: 🔑 需要登录

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `air_remain_amp` | number | 空调剩余电量（度） |
| `room_remain_amp` | number | 房间剩余电量（度） |


### GET `/electricity/buildings`

**获取楼栋列表**

根据校区获取楼栋列表

**认证**: 🌐 公开接口

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `xiaoqu` | query | `string` | 是 | 校区代码 (OldS=本部, NewS=东区) |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `id` | string | 楼栋ID |
| `name` | string | 楼栋名称 |


---

## 教务系统

### GET `/jwxt/course`

**查询课程表**

查询整个学期的课程表

**认证**: 🔑 需要登录

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `semester` | query | `string` | 否 | 开课学期，如 2024-2025-1 |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `class_room` | string | 教室 |
| `course_name` | string | 课程名称 |
| `section` | string | 节次（第1,2节 / 第3,4节...） |
| `teacher` | string | 教师 |
| `week_range` | string | 周次 |
| `weekday` | string | 星期 |


### GET `/jwxt/daily`

**查询当日课表**

根据日期查询当天的课程安排

**认证**: 🔑 需要登录

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `rq` | query | `string` | 是 | 日期，如 2026-06-11 |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `class_room` | string | 上课地点 |
| `course_name` | string | 课程名称 |
| `day_of_week` | integer | 星期（1=星期一 ... 7=星期日） |
| `section` | string | 节次（第1,2节 / 第3,4节...） |


### GET `/jwxt/exam`

**查询考试安排**

查询教务系统考试安排

**认证**: 🔑 需要登录

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `semester` | query | `string` | 否 | 开课学期，如 2024-2025-1 |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `course_name` | string | 课程名称 |
| `exam_room` | string | 考场 |
| `exam_time` | string | 考试时间 |
| `seat_num` | string | 座位号 |
| `teacher` | string | 授课教师 |


### GET `/jwxt/grades`

**查询成绩**

查询教务系统成绩

**认证**: 🔑 需要登录

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `semester` | query | `string` | 否 | 开课学期，如 2024-2025-1 |
| `course` | query | `string` | 否 | 课程名称，支持模糊查询 |
| `type` | query | `string` | 否 | 课程性质，可选值：必修、选修 |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `cj0708id` | string | 成绩记录ID |
| `course_attr` | string | 课程属性 |
| `course_name` | string | 课程名称 |
| `course_nature` | string | 课程性质 |
| `credit` | string | 学分 |
| `gpa` | string | 绩点 |
| `jx0404id` | string | 成绩明细链接参数（从成绩列的 <a> 链接中提取） |
| `score` | string | 成绩 |
| `score_tag` | string | 成绩标识 |
| `serial_number` | string | 序号 |
| `total_hours` | string | 总学时 |
| `zcj` | string | 总成绩（与 score 相同） |


### GET `/jwxt/grades/detail`

**查询成绩明细**

查询某门课程的平时分、期末成绩等明细

**认证**: 🔑 需要登录

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `jx0404id` | query | `string` | 是 | 教学任务ID |
| `cj0708id` | query | `string` | 是 | 成绩记录ID |
| `zcj` | query | `string` | 是 | 总成绩 |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `final_exam_ratio` | string | 期末成绩比例 |
| `final_exam_score` | string | 期末成绩 |
| `lab_ratio` | string | 实验成绩比例 |
| `lab_score` | string | 实验成绩 |
| `regular_ratio` | string | 平时成绩比例 |
| `regular_score` | string | 平时成绩 |
| `total_score` | string | 总成绩 |


### GET `/jwxt/weekly`

**按日期查询周课表**

根据日期查询该周每天的所有课程安排

**认证**: 🔑 需要登录

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `rq` | query | `string` | 否 | 日期，如 2026-06-11（默认今天） |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `class_room` | string | 上课地点 |
| `course_name` | string | 课程名称 |
| `day_of_week` | integer | 星期（1=星期一 ... 7=星期日） |
| `section` | string | 节次（第1,2节 / 第3,4节...） |


---

## 空教室

### GET `/classroom/free`

**查询空教室**

根据校区、楼栋、日期、时间段和座位数查询空教室

**认证**: 🔑 需要登录

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `XQMC` | query | `string` | 是 | 校区名 |
| `LHMC` | query | `string` | 是 | 楼栋名 |
| `queryDate` | query | `string` | 是 | 日期 (格式: 2026-06-20) |
| `timeSlot` | query | `string` | 是 | 时间段 (1-2, 3-4, 5-6, 7-8, 1-4, 5-8, 9-11, 1-11) |
| `ZWS` | query | `integer` | 否 | 座位数 (可选) |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `JSMC` | string |  |
| `ZWS` | string |  |


---

## 新闻

### GET `/news`

**获取新闻列表**

获取学校新闻（学业通知/公告通知/学校要闻），不传type则获取全部并按时间排序

**认证**: 🌐 公开接口

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `type` | query | `string` | 否 | 新闻类别: academic(学业通知) / announcement(公告通知) / school(学校要闻)，不传则返回全部 |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `content` | string | 内容 |
| `date` | string | 发布日期 |
| `title` | string | 新闻标题 |
| `url` | string | 原文链接 |


### GET `/news/article`

**获取文章正文**

根据文章URL获取完整HTML正文内容

**认证**: 🌐 公开接口

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `url` | query | `string` | 是 | 文章URL |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `content` | string | HTML正文内容 |
| `title` | string | 文章标题 |


---

## 食堂

### GET `/cafeteria/categories`

**菜品分类列表（客户）**

客户端查询所有菜品分类，同 ListCategories 逻辑

**认证**: 🌐 公开接口

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `created_at` | string |  |
| `id` | integer |  |
| `name` | string |  |
| `sort_order` | integer |  |


### GET `/cafeteria/compare`

**菜品比价**

同分类模糊比价，支持全校跨食堂/单食堂，按价格升降序，聚合展示均价/最高/最低价

**认证**: 🌐 公开接口

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `campus_id` | query | `integer` | 否 | 校区ID |
| `cafeteria_id` | query | `integer` | 否 | 食堂ID（为空则全校比价） |
| `category_id` | query | `integer` | 是 | 分类ID |
| `keyword` | query | `string` | 否 | 菜品关键词 |
| `sort` | query | `string` | 否 | 排序 asc/desc（默认asc） |
| `page` | query | `integer` | 否 | 页码 |
| `size` | query | `integer` | 否 | 每页条数 |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `items` | array[`types.DishVO`] |  |
| `stats` | `types.CompareStats` |  |
| `total` | integer |  |


### GET `/cafeteria/dishes`

**菜品查询（客户）**

客户端多条件查询菜品，同 ListDishes 逻辑

**认证**: 🌐 公开接口

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `page` | query | `integer` | 否 | 页码 |
| `size` | query | `integer` | 否 | 每页条数 |
| `campus_id` | query | `integer` | 否 | 校区ID |
| `cafeteria_id` | query | `integer` | 否 | 食堂ID |
| `window_id` | query | `integer` | 否 | 窗口ID |
| `category_id` | query | `integer` | 否 | 分类ID |
| `keyword` | query | `string` | 否 | 菜品名称关键词 |
| `price_min` | query | `number` | 否 | 最低价 |
| `price_max` | query | `number` | 否 | 最高价 |
| `status` | query | `integer` | 否 | 状态 1-在售 0-下架 |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `rows` | any |  |
| `total` | integer |  |


### GET `/cafeteria/windows`

**窗口列表（客户）**

客户端查询食堂窗口列表，同 ListWindows 逻辑

**认证**: 🌐 公开接口

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `page` | query | `integer` | 否 | 页码 |
| `size` | query | `integer` | 否 | 每页条数 |
| `campus_id` | query | `integer` | 否 | 校区ID |
| `cafeteria_id` | query | `integer` | 否 | 食堂ID |
| `keyword` | query | `string` | 否 | 关键词 |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `rows` | any |  |
| `total` | integer |  |


---

## 食堂管理

### GET `/admin/dish`

**菜品列表**

多条件查询菜品（支持校区、食堂、窗口、分类、关键词、价格区间、状态筛选和分页）

**认证**: 🔐 需要管理员权限

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `page` | query | `integer` | 否 | 页码 |
| `size` | query | `integer` | 否 | 每页条数 |
| `campus_id` | query | `integer` | 否 | 校区ID |
| `cafeteria_id` | query | `integer` | 否 | 食堂ID |
| `window_id` | query | `integer` | 否 | 窗口ID |
| `category_id` | query | `integer` | 否 | 分类ID |
| `keyword` | query | `string` | 否 | 菜品名称关键词 |
| `price_min` | query | `number` | 否 | 最低价 |
| `price_max` | query | `number` | 否 | 最高价 |
| `status` | query | `integer` | 否 | 状态 1-在售 0-下架 |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `rows` | any |  |
| `total` | integer |  |


### POST `/admin/dish`

**新增菜品**

创建新菜品

**认证**: 🔐 需要管理员权限

**请求体**:

| 字段 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| `category_id` | integer | 否 |  |
| `created_at` | string | 否 |  |
| `id` | integer | 否 |  |
| `name` | string | 否 |  |
| `origin_price` | number | 否 |  |
| `price` | number | 否 |  |
| `status` | integer | 否 |  |
| `tags` | string | 否 |  |
| `window_id` | integer | 否 |  |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `category_id` | integer |  |
| `created_at` | string |  |
| `id` | integer |  |
| `name` | string |  |
| `origin_price` | number |  |
| `price` | number |  |
| `status` | integer |  |
| `tags` | string |  |
| `window_id` | integer |  |


### GET `/admin/dish-category`

**菜品分类列表**

查询所有菜品分类

**认证**: 🔐 需要管理员权限

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `created_at` | string |  |
| `id` | integer |  |
| `name` | string |  |
| `sort_order` | integer |  |


### POST `/admin/dish-category`

**新增菜品分类**

创建菜品分类（如面食、荤菜）

**认证**: 🔐 需要管理员权限

**请求体**:

| 字段 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| `created_at` | string | 否 |  |
| `id` | integer | 否 |  |
| `name` | string | 否 |  |
| `sort_order` | integer | 否 |  |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `created_at` | string |  |
| `id` | integer |  |
| `name` | string |  |
| `sort_order` | integer |  |


### PUT `/admin/dish-category/{id}`

**编辑菜品分类**

更新菜品分类名称或排序

**认证**: 🔐 需要管理员权限

**路径参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `id` | path | `integer` | 是 | 分类ID |

**请求体**:


**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `code` | integer | 业务状态码 |
| `data` | any | 返回数据 |
| `message` | string | 提示信息 |


### DELETE `/admin/dish-category/{id}`

**删除菜品分类**

**认证**: 🔐 需要管理员权限

**路径参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `id` | path | `integer` | 是 | 分类ID |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `code` | integer | 业务状态码 |
| `data` | any | 返回数据 |
| `message` | string | 提示信息 |


### POST `/admin/dish/batch`

**批量导入菜品**

同窗口批量导入菜品，减少重复操作

**认证**: 🔐 需要管理员权限

**请求体**:

| 字段 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| `dishes` | array[`types.BatchDishItem`] | 是 |  |
| `window_id` | integer | 是 |  |


### PUT `/admin/dish/{id}`

**编辑菜品**

更新菜品信息

**认证**: 🔐 需要管理员权限

**路径参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `id` | path | `integer` | 是 | 菜品ID |

**请求体**:


**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `code` | integer | 业务状态码 |
| `data` | any | 返回数据 |
| `message` | string | 提示信息 |


### DELETE `/admin/dish/{id}`

**删除菜品**

**认证**: 🔐 需要管理员权限

**路径参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `id` | path | `integer` | 是 | 菜品ID |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `code` | integer | 业务状态码 |
| `data` | any | 返回数据 |
| `message` | string | 提示信息 |


### GET `/admin/synonym`

**同义词列表**

查询同义词映射列表，支持关键词搜索和分页

**认证**: 🔐 需要管理员权限

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `page` | query | `integer` | 否 | 页码 |
| `size` | query | `integer` | 否 | 每页条数 |
| `keyword` | query | `string` | 否 | 搜索原始词或同义词 |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `rows` | any |  |
| `total` | integer |  |


### POST `/admin/synonym`

**新增同义词**

创建食材同义词映射

**认证**: 🔐 需要管理员权限

**请求体**:

| 字段 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| `created_at` | string | 否 |  |
| `id` | integer | 否 |  |
| `synonym` | string | 否 |  |
| `word` | string | 否 |  |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `created_at` | string |  |
| `id` | integer |  |
| `synonym` | string |  |
| `word` | string |  |


### PUT `/admin/synonym/{id}`

**编辑同义词**

更新同义词映射

**认证**: 🔐 需要管理员权限

**路径参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `id` | path | `integer` | 是 | 同义词ID |

**请求体**:


**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `code` | integer | 业务状态码 |
| `data` | any | 返回数据 |
| `message` | string | 提示信息 |


### DELETE `/admin/synonym/{id}`

**删除同义词**

删除同义词映射

**认证**: 🔐 需要管理员权限

**路径参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `id` | path | `integer` | 是 | 同义词ID |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `code` | integer | 业务状态码 |
| `data` | any | 返回数据 |
| `message` | string | 提示信息 |


### GET `/admin/window`

**窗口列表**

查询食堂窗口列表，支持按校区、食堂、关键词筛选和分页

**认证**: 🔐 需要管理员权限

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `page` | query | `integer` | 否 | 页码 |
| `size` | query | `integer` | 否 | 每页条数 |
| `campus_id` | query | `integer` | 否 | 校区ID |
| `cafeteria_id` | query | `integer` | 否 | 食堂ID |
| `keyword` | query | `string` | 否 | 关键词 |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `rows` | any |  |
| `total` | integer |  |


### POST `/admin/window`

**新增窗口**

创建新的食堂窗口

**认证**: 🔐 需要管理员权限

**请求体**:

| 字段 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| `cafeteria_id` | integer | 否 |  |
| `campus_id` | integer | 否 |  |
| `created_at` | string | 否 |  |
| `desc` | string | 否 |  |
| `id` | integer | 否 |  |
| `name` | string | 否 |  |
| `status` | integer | 否 |  |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `cafeteria_id` | integer |  |
| `campus_id` | integer |  |
| `created_at` | string |  |
| `desc` | string |  |
| `id` | integer |  |
| `name` | string |  |
| `status` | integer |  |


### PUT `/admin/window/{id}`

**编辑窗口**

更新窗口信息（名称、食堂、校区、状态等）

**认证**: 🔐 需要管理员权限

**路径参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `id` | path | `integer` | 是 | 窗口ID |

**请求体**:


**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `code` | integer | 业务状态码 |
| `data` | any | 返回数据 |
| `message` | string | 提示信息 |


### DELETE `/admin/window/{id}`

**删除窗口**

删除食堂窗口（软删除）

**认证**: 🔐 需要管理员权限

**路径参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `id` | path | `integer` | 是 | 窗口ID |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `code` | integer | 业务状态码 |
| `data` | any | 返回数据 |
| `message` | string | 提示信息 |


---

## 通知公告

### GET `/admin/notification`

**通知列表**

查询通知列表，支持分页和状态筛选

**认证**: 🔐 需要管理员权限

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `page` | query | `integer` | 否 | 页码 |
| `size` | query | `integer` | 否 | 每页条数 |
| `status` | query | `string` | 否 | 状态: draft/published |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `rows` | any |  |
| `total` | integer |  |


### POST `/admin/notification`

**新增通知**

创建系统通知

**认证**: 🔐 需要管理员权限

**请求体**:

| 字段 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| `content` | string | 否 |  |
| `status` | string | 否 | draft / published |
| `title` | string | 否 |  |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `content` | string |  |
| `created_at` | string |  |
| `id` | integer |  |
| `status` | string |  |
| `title` | string |  |
| `updated_at` | string |  |


### PUT `/admin/notification/{id}`

**编辑通知**

更新系统通知

**认证**: 🔐 需要管理员权限

**路径参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `id` | path | `integer` | 是 | 通知ID |

**请求体**:

| 字段 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| `content` | string | 否 |  |
| `status` | string | 否 |  |
| `title` | string | 否 |  |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `content` | string |  |
| `created_at` | string |  |
| `id` | integer |  |
| `status` | string |  |
| `title` | string |  |
| `updated_at` | string |  |


### DELETE `/admin/notification/{id}`

**删除通知**

删除系统通知

**认证**: 🔐 需要管理员权限

**路径参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `id` | path | `integer` | 是 | 通知ID |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `code` | integer | 业务状态码 |
| `data` | any | 返回数据 |
| `message` | string | 提示信息 |


### GET `/notification/latest`

**获取最新通知**

获取最新一条已发布通知，可传 since 参数（ISO时间戳）仅返回更新的通知

**认证**: 🌐 公开接口

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `since` | query | `string` | 否 | ISO时间戳，仅返回此时间之后的通知 |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `content` | string |  |
| `created_at` | string |  |
| `id` | integer |  |
| `title` | string |  |


---

## 监控统计

### GET `/admin/stats/hot-ips`

**高频 IP 检测**

检测请求频率异常的 IP（基于 Redis 实时排行，超过平均值的 3 倍标记为高）

**认证**: 🔐 需要管理员权限

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `ip` | string |  |
| `requests` | integer |  |
| `risk` | string |  |
| `threshold` | integer |  |


### GET `/admin/stats/ips`

**IP 请求统计**

按 IP 维度统计今日请求量

**认证**: 🔐 需要管理员权限

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `page` | query | `integer` | 否 | 页码（默认1） |
| `size` | query | `integer` | 否 | 每页条数（默认20，最大100） |


### GET `/admin/stats/login-logs`

**登录日志**

查询用户登录记录（支持筛选和分页）

**认证**: 🔐 需要管理员权限

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `page` | query | `integer` | 否 | 页码（默认1） |
| `size` | query | `integer` | 否 | 每页条数（默认20，最大100） |
| `user_id` | query | `string` | 否 | 用户ID |
| `type` | query | `integer` | 否 | 登录类型：1-密码 2-微信 3-注册 4-VPN 5-教务 6-晚寝 |
| `success` | query | `integer` | 否 | 状态：1-成功 0-失败 |
| `start_date` | query | `string` | 否 | 开始日期 (2006-01-02) |
| `end_date` | query | `string` | 否 | 结束日期 (2006-01-02) |


### GET `/admin/stats/operation-logs`

**操作日志**

查询用户操作记录（支持筛选和分页）

**认证**: 🔐 需要管理员权限

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `page` | query | `integer` | 否 | 页码（默认1） |
| `size` | query | `integer` | 否 | 每页条数（默认20，最大100） |
| `user_id` | query | `string` | 否 | 用户ID |
| `action` | query | `string` | 否 | 操作标识（如 GET_jwxt_grades、bind、sign） |
| `type` | query | `integer` | 否 | 子系统类型：1-用户 2-晚寝 3-教务 4-VPN 5-电费 6-空教室 7-洗衣 8-新闻 |
| `success` | query | `integer` | 否 | 状态：1-成功 0-失败 |
| `start_date` | query | `string` | 否 | 开始日期 (2006-01-02) |
| `end_date` | query | `string` | 否 | 结束日期 (2006-01-02) |


### GET `/admin/stats/summary`

**监控概览**

获取今日请求量、活跃用户数、IP数、小时分布、Top接口/IP排行

**认证**: 🔐 需要管理员权限

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `hourly` | array[integer] |  |
| `today_ips` | integer |  |
| `today_requests` | integer |  |
| `today_users` | integer |  |
| `top_ips` | array[`types.IPCount`] |  |
| `top_paths` | array[`types.PathCount`] |  |
| `weekly_requests` | array[`types.DailyCount`] |  |


### GET `/admin/stats/users`

**用户请求统计**

按用户维度统计今日请求量

**认证**: 🔐 需要管理员权限

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `page` | query | `integer` | 否 | 页码（默认1） |
| `size` | query | `integer` | 否 | 每页条数（默认20，最大100） |


---

## 打分排行

### POST `/admin/vote/refresh-rankings`

**刷新排行榜**

手动触发窗口评分聚合计算（贝叶斯平滑），仅管理员可调用

**认证**: 🔐 需要管理员权限

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `code` | integer | 业务状态码 |
| `data` | any | 返回数据 |
| `message` | string | 提示信息 |


### GET `/vote/rankings`

**窗口排行榜**

获取窗口综合评分排行榜，支持按校区/食堂筛选

**认证**: 🔑 需要登录

**查询参数**:

| 参数名 | 位置 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- | --- |
| `campus_id` | query | `integer` | 否 | 校区ID |
| `cafeteria_id` | query | `integer` | 否 | 食堂ID |
| `page` | query | `integer` | 否 | 页码 |
| `size` | query | `integer` | 否 | 每页条数 |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `rows` | any |  |
| `total` | integer |  |


### POST `/vote/submit`

**提交打分**

提交一组或多组窗口打分（支持部分提交），后端校验总和=10、防刷、同质化检测

**认证**: 🔑 需要登录

**请求体**:

| 字段 | 类型 | 必填 | 描述 |
| --- | --- | --- | --- |
| `tasks` | array[`types.VoteTaskItem`] | 是 |  |

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `code` | integer | 业务状态码 |
| `data` | any | 返回数据 |
| `message` | string | 提示信息 |


### GET `/vote/tasks`

**获取当日打分任务**

获取当前用户当日的 10 组窗口配对任务，首次调用自动生成

**认证**: 🔑 需要登录

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `id` | integer |  |
| `left_name` | string |  |
| `left_window_id` | integer |  |
| `right_name` | string |  |
| `right_window_id` | integer |  |
| `score_left` | integer | -1 未打分 |
| `score_right` | integer | -1 未打分 |
| `status` | integer | 0-待提交 1-已提交 |


---

## 洗衣机

### GET `/laundry`

**查询洗衣机状态**

根据用户绑定的宿舍楼栋，查询洗衣机设备列表及状态

**认证**: 🔑 需要登录

**响应数据**:

| 字段 | 类型 | 描述 |
| --- | --- | --- |
| `items` | array[`types.LaundryDeviceVO`] |  |
| `total` | integer |  |

