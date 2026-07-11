package types

import dormdomain "github.com/domye/campus/internal/dorm/domain"

// DormBindingRequest 绑定宿舍请求
type DormBindingRequest = dormdomain.DormBindingRequest

// DormBindingResponse 宿舍绑定响应
type DormBindingResponse = dormdomain.DormBindingResponse

// DormBuildingItem 楼栋项
type DormBuildingItem = dormdomain.DormBuildingItem

// DormBuildingListResponse 楼栋列表响应
type DormBuildingListResponse = dormdomain.DormBuildingListResponse

// DormLoginRequest 晚寝系统登录请求
type DormLoginRequest = dormdomain.DormLoginRequest

// DormLoginResponse 晚寝系统登录响应
type DormLoginResponse = dormdomain.DormLoginResponse

// DormBindResponse 绑定结果响应
type DormBindResponse = dormdomain.DormBindResponse

// DormTaskResponse 原始API响应
type DormTaskResponse = dormdomain.DormTaskResponse

// DormTaskInfoRaw 原始API嵌套结构
type DormTaskInfoRaw = dormdomain.DormTaskInfoRaw

// DormTaskInfo 宿舍任务信息
type DormTaskInfo = dormdomain.DormTaskInfo

// DormWechatConfigResponse 微信签名配置响应
type DormWechatConfigResponse = dormdomain.DormWechatConfigResponse

// FloatOneDecimal 自定义JSON序列化
type FloatOneDecimal = dormdomain.FloatOneDecimal

// DormSignRequest 签到请求
type DormSignRequest = dormdomain.DormSignRequest

// DormSignResponse 签到响应
type DormSignResponse = dormdomain.DormSignResponse
