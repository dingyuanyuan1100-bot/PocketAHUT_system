package electricity

// BuildingItem 楼栋列表项
type BuildingItem struct {
	LdId   string `json:"ld_Id"`
	LdName string `json:"ld_Name"`
}

// BalanceResult 电费余额结果
type BalanceResult struct {
	AirRemainAmp  float64 `json:"air_remain_amp"`
	RoomRemainAmp float64 `json:"room_remain_amp"`
}
