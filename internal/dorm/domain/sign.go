package domain

import "fmt"

// DormTaskResponse 原始API响应
type DormTaskResponse struct {
	Data DormTaskInfoRaw `json:"data"`
}

// DormTaskInfoRaw 原始API嵌套结构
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

// DormTaskInfo 宿舍任务信息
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

func (f FloatOneDecimal) MarshalJSON() ([]byte, error) {
	s := fmt.Sprintf("%.1f", float32(f))
	return []byte(s), nil
}

// DormSignRequest 签到请求
type DormSignRequest struct {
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
}

// DormSignResponse 签到响应
type DormSignResponse struct {
	Code    int    `json:"code"`
	Success bool   `json:"success"`
	Msg     string `json:"msg"`
	Data    any    `json:"data"`
}
