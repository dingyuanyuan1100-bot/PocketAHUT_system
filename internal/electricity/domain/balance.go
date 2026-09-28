package domain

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
