package application

import "github.com/domye/campus/pkg/constants"

const (
	// DormWechatConfigURL 获取微信签名配置地址
	DormWechatConfigURL = constants.DormBaseURL + "/api/flySource-base/wechat/getWechatMpConfig"
	// DormSignURL 签到地址
	DormSignURL = constants.DormBaseURL + "/api/flySource-yxgl/dormSignRecord/stuSign"
	// DormSignRecordListURL 签到记录列表地址
	DormSignRecordListURL = constants.DormBaseURL + "/api/flySource-yxgl/dormSignRecord/getListForApp"
	// DormSignStatusURL 单日签到状态地址
	DormSignStatusURL = constants.DormBaseURL + "/api/flySource-yxgl/dormSignRecord/getOne"
)

// ==================== 宿舍绑定（电费查询） ====================

// DormBindingRequest 绑定宿舍请求
type DormBindingRequest struct {
	Xiaoqu string `json:"xiaoqu" binding:"required"`  // 校区代码
	LdID   string `json:"ld_id" binding:"required"`   // 楼栋ID
	RoomNo string `json:"room_no" binding:"required"` // 房间号（3位数字）
}

// DormBindingResponse 宿舍绑定响应
type DormBindingResponse struct {
	Xiaoqu string `json:"xiaoqu"`  // 校区代码
	LdID   string `json:"ld_id"`   // 楼栋ID
	RoomNo string `json:"room_no"` // 房间号
}

// DormBindingVO 宿舍绑定视图对象（与 DormBindingResponse 同构，类型别名保持 API 兼容）
type DormBindingVO = DormBindingResponse

// ==================== 晚寝签到 ====================

// DormTaskInfo 宿舍签到任务信息
type DormTaskInfo struct {
	BedID       string `json:"bedId"`       // 床位ID
	UserID      string `json:"userId"`      // 用户ID
	DormID      string `json:"dormId"`      // 楼栋ID
	DormNo      string `json:"dormNo"`      // 楼栋编号
	DormName    string `json:"dormName"`    // 楼栋名称
	RoomID      string `json:"roomId"`      // 房间ID
	RoomNo      string `json:"roomNo"`      // 房间号
	LocationLat string `json:"locationLat"` // 纬度
	LocationLng string `json:"locationLng"` // 经度
}

// DormSignResult 签到结果
type DormSignResult struct {
	Code    int    `json:"code"`
	Success bool   `json:"success"`
	Msg     string `json:"msg"`
}

// DormSignRecordItem 签到记录条目（只保留前端列表展示所需字段）
type DormSignRecordItem struct {
	SignDate       string `json:"signDate"`       // 签到日期
	SignStatusName string `json:"signStatusName"` // 签到状态文案
}

// DormSignStatus 单日签到状态
type DormSignStatus struct {
	SignStatusName string `json:"signStatusName"` // 签到状态文案
}

// ==================== 内部类型 ====================

// dormTaskResponse 晚寝任务原始响应
type dormTaskResponse struct {
	Data dormTaskInfoRaw `json:"data"`
}

// dormTaskInfoRaw 原始API返回的嵌套结构（复用 DormTaskInfo，字段一一对应）
type dormTaskInfoRaw struct {
	DormitoryRegisterVO DormTaskInfo `json:"dormitoryRegisterVO"`
}

// dormWechatConfigResponse 微信签名配置响应
type dormWechatConfigResponse struct {
	Data dormWechatConfigData `json:"data"`
}

type dormWechatConfigData struct {
	AppID     string `json:"appId"`
	Timestamp string `json:"timestamp"`
	NonceStr  string `json:"nonceStr"`
	Signature string `json:"signature"`
}

// dormSignRequest 签到请求体
type dormSignRequest struct {
	SignType         uint8  `json:"signType"`
	TaskID           string `json:"taskId"`
	SignLat          string `json:"signLat"`
	SignLng          string `json:"signLng"`
	LocationAccuracy string `json:"locationAccuracy"`
	StuTaskID        string `json:"stuTaskId"`
	ScanCode         string `json:"scanCode"`
	ScanType         string `json:"scanType"`
	RoomID           string `json:"roomId"`
	SignCode         string `json:"signCode"`
	SignKey          string `json:"signKey"`
}

// dormSignRecordListResponse 签到记录列表原始响应（分页字段只用于取满一页，不透出）
type dormSignRecordListResponse struct {
	Data struct {
		Records []DormSignRecordItem `json:"records"`
	} `json:"data"`
}

// dormSignStatusResponse 单日签到状态原始响应
type dormSignStatusResponse struct {
	Data struct {
		SignStatusName string `json:"signStatusName"`
	} `json:"data"`
}

// dormSignResponse 签到原始响应
type dormSignResponse struct {
	Code    int    `json:"code"`
	Success bool   `json:"success"`
	Msg     string `json:"msg"`
	Data    any    `json:"data"`
}
