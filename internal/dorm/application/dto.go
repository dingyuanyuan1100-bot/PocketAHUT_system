package application

// DormBaseURL 晚寝系统基础地址
const DormBaseURL = "https://xskq.ahut.edu.cn"

const (
	// DormWechatConfigURL 获取微信签名配置地址
	DormWechatConfigURL = DormBaseURL + "/api/flySource-base/wechat/getWechatMpConfig"
	// DormSignURL 签到地址
	DormSignURL = DormBaseURL + "/api/flySource-yxgl/dormSignRecord/stuSign"
)

// ==================== 宿舍绑定（电费查询） ====================

// DormBindingRequest 绑定宿舍请求
type DormBindingRequest struct {
	Xiaoqu string `json:"xiaoqu" binding:"required"`  // 校区代码
	LdId   string `json:"ld_id" binding:"required"`   // 楼栋ID
	RoomNo string `json:"room_no" binding:"required"` // 房间号（3位数字）
}

// DormBindingResponse 宿舍绑定响应
type DormBindingResponse struct {
	Xiaoqu string `json:"xiaoqu"`  // 校区代码
	LdId   string `json:"ld_id"`   // 楼栋ID
	RoomNo string `json:"room_no"` // 房间号
}

// DormBindingVO 宿舍绑定视图对象
type DormBindingVO struct {
	Xiaoqu string `json:"xiaoqu"`  // 校区代码
	LdId   string `json:"ld_id"`   // 楼栋ID
	RoomNo string `json:"room_no"` // 房间号
}

// ==================== 晚寝签到 ====================

// DormTaskInfo 宿舍签到任务信息
type DormTaskInfo struct {
	BedId       string `json:"bedId"`       // 床位ID
	UserId      string `json:"userId"`      // 用户ID
	DormId      string `json:"dormId"`      // 楼栋ID
	DormNo      string `json:"dormNo"`      // 楼栋编号
	DormName    string `json:"dormName"`    // 楼栋名称
	RoomId      string `json:"roomId"`      // 房间ID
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

// ==================== 内部类型 ====================

// dormTaskResponse 晚寝任务原始响应
type dormTaskResponse struct {
	Data dormTaskInfoRaw `json:"data"`
}

// dormTaskInfoRaw 原始API返回的嵌套结构
type dormTaskInfoRaw struct {
	DormitoryRegisterVO dormRegisterVO `json:"dormitoryRegisterVO"`
}

// dormRegisterVO 宿舍注册信息视图
type dormRegisterVO struct {
	BedId       string `json:"bedId"`
	UserId      string `json:"userId"`
	DormId      string `json:"dormId"`
	DormNo      string `json:"dormNo"`
	DormName    string `json:"dormName"`
	RoomId      string `json:"roomId"`
	RoomNo      string `json:"roomNo"`
	LocationLat string `json:"locationLat"`
	LocationLng string `json:"locationLng"`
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
	TaskId           string `json:"taskId"`
	SignLat          string `json:"signLat"`
	SignLng          string `json:"signLng"`
	LocationAccuracy string `json:"locationAccuracy"`
	StuTaskId        string `json:"stuTaskId"`
	ScanCode         string `json:"scanCode"`
	ScanType         string `json:"scanType"`
	RoomId           string `json:"roomId"`
	SignCode         string `json:"signCode"`
	SignKey          string `json:"signKey"`
}

// dormSignResponse 签到原始响应
type dormSignResponse struct {
	Code    int    `json:"code"`
	Success bool   `json:"success"`
	Msg     string `json:"msg"`
	Data    any    `json:"data"`
}
