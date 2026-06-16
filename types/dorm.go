package types

import "fmt"

// ==================== 宿舍绑定 ====================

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

// DormBuildingItem 楼栋项
type DormBuildingItem struct {
	Id   string `json:"id"`   // 楼栋ID
	Name string `json:"name"` // 楼栋名称
}

// DormBuildingListResponse 楼栋列表响应
type DormBuildingListResponse struct {
	Code int                `json:"Code"`
	Msg  string             `json:"Msg"`
	Data []DormBuildingItem `json:"Data"`
}

func (r DormBuildingListResponse) GetCode() int { return r.Code }

// ==================== 晚寝签到 ====================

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

// dormTaskResponse 用于解析原始API响应
type DormTaskResponse struct {
	Data DormTaskInfoRaw `json:"data"`
}

// dormTaskInfo 用于解析原始API响应的嵌套结构
type DormTaskInfoRaw struct {
	DormitoryRegisterVO struct {
		BedId       string `json:"bedId"`
		UserId      string `json:"userId"`
		DormId      string `json:"dormId"`
		DormNo      string `json:"dormNo"`
		DormName    string `json:"dormName"`
		RoomId      string `json:"roomId"`
		RoomNo      string `json:"roomNo"`
		LocationLat string `json:"locationLat"`
		LocationLng string `json:"locationLng"`
	} `json:"dormitoryRegisterVO"`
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

type FloatOneDecimal float32

// 实现了一个自定义的json序列化，因为学校的系统中只对位置精度保留一位小数
func (f FloatOneDecimal) MarshalJSON() ([]byte, error) {
	s := fmt.Sprintf("%.1f", float32(f))
	return []byte(s), nil
}

// DormSignRequest 签到请求
type DormSignRequest struct {
	SignType         uint8           `json:"signType"`
	TaskId           string          `json:"taskId"`
	SignLat          string          `json:"signLat"`
	SignLng          string          `json:"signLng"`
	LocationAccuracy FloatOneDecimal `json:"locationAccuracy"`
	StuTaskId        string          `json:"stuTaskId"`
	ScanCode         string          `json:"scanCode"`
	ScanType         string          `json:"scanType"`
	RoomId           string          `json:"roomId"`
	SignCode         string          `json:"signCode"`
}

// DormSignInfo 签到信息
// 签到字段：signType, taskId, signLat, signLng, locationAccuracy, stuTaskId, scanCode, scanType, roomId, signKey, signCode
type DormSignResponse struct {
	Code    int    `json:"code"`
	Success bool   `json:"success"`
	Msg     string `json:"msg"`
	Data    any    `json:"data"`
}
