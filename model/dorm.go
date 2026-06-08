package model

// DormLoginRequest 晚寝系统登录请求
type DormLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// DormLoginResponse 晚寝系统登录响应
type DormLoginResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
	UserId       int    `json:"user_id"`
	Username     string `json:"username"`
	NickName     string `json:"nick_name"`
}

// DormBindResponse 绑定结果响应
type DormBindResponse struct {
	SysCode  string `json:"sys_code"`
	Username string `json:"username"`
	NickName string `json:"nick_name"`
	BindTime int64  `json:"bind_time"`
}

// DormTaskRequest 获取宿舍任务信息请求
type DormTaskRequest struct {
	SignDate string `form:"signDate" binding:"required"` // YYYY-MM-DD
}

// DormTaskInfo 宿舍任务信息（返回给用户的扁平结构）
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
	TaskId      string `json:"taskId"`      // 任务ID
}

// DormWechatConfigResponse 微信签名配置响应
type DormWechatConfigResponse struct {
	Data struct {
		AppID     string `json:"appId"`
		Timestamp string `json:"timestamp"`
		NonceStr  string `json:"nonceStr"`
		Signature string `json:"signature"`
	} `json:"data"`
}

// DormSignRequest 签到请求
type DormSignRequest struct {
	SignDate string `json:"signDate" binding:"required"` // YYYY-MM-DD
}

// DormSignInfo 签到信息
// 签到字段：signType, taskId, signLat, signLng, locationAccuracy, stuTaskId, scanCode, scanType, roomId, signKey, signCode

type DormSignResponse struct {
	Code    int    `json:"code"`
	Success bool   `json:"success"`
	Msg     string `json:"msg"`
	Data    any    `json:"data"`
}