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
	TaskID   string `form:"taskId" binding:"required"`
	SignDate string `form:"signDate" binding:"required"` // YYYY-MM-DD
}

// DormTaskInfo 宿舍任务信息
type DormTaskInfo struct {
	DormitoryRegisterVO struct {
		RoomID     string `json:"roomId"`     // 宿舍房间ID
		LocationLat string `json:"locationLat"` // 纬度
		LocationLng string `json:"locationLng"` // 经度
	} `json:"dormitoryRegisterVO"`
}

// DormTaskResponse 获取宿舍任务响应
type DormTaskResponse struct {
	Data DormTaskInfo `json:"data"`
}