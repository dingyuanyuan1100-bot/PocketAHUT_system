package domain

// HasCode 响应码接口（用于泛型约束）
type HasCode interface {
	GetCode() int
}

// ElectricityLoginResult 电费系统登录结果
type ElectricityLoginResult struct {
	Success bool              `json:"success"`
	Code    int               `json:"code"`
	Msg     string            `json:"msg"`
	Cookies map[string]string `json:"cookies,omitempty"`
}

// ElectricityBalanceRequest 查询电费余额请求
type ElectricityBalanceRequest struct {
	Xiaoqu string `json:"xiaoqu" form:"xiaoqu"`   // 校区代码
	LdName string `json:"ld_Name" form:"ld_Name"` // 楼栋名称
	LdId   string `json:"ld_Id" form:"ld_Id"`     // 楼栋ID
	RoomNo string `json:"Room_No" form:"Room_No"` // 房间号（必须3位数字）
}

// ElectricityBalanceResponse 查询电费余额响应
type ElectricityBalanceResponse struct {
	Code int                     `json:"Code"`
	Msg  string                  `json:"Msg"`
	Data *ElectricityBalanceData `json:"Data"`
}

func (r ElectricityBalanceResponse) GetCode() int { return r.Code }

// ElectricityBalanceData 查询电费余额数据
type ElectricityBalanceData struct {
	RemainAmp float64 `json:"RemainAmp"` // 剩余电量（度）
}

// ElectricityBalanceResult 电费余额结果
type ElectricityBalanceResult struct {
	AirRemainAmp  float64 `json:"air_remain_amp"`  // 空调剩余电量（度）
	RoomRemainAmp float64 `json:"room_remain_amp"` // 房间剩余电量（度）
}
