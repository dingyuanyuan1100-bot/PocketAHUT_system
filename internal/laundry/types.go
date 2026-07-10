package laundry

// DeviceItem 洗衣机设备项
type DeviceItem struct {
	Id                  int    `json:"id"`
	Name                string `json:"name"`
	Imei                string `json:"imei"`
	FloorCode           string `json:"floorCode"`
	State               int    `json:"state"`
	EnableReserve       bool   `json:"enableReserve"`
	ReserveState        int    `json:"reserveState"`
	LastMaintenanceTime any    `json:"lastMaintenanceTime"`
	FinishTime          any    `json:"finishTime"`
	DeviceId            int    `json:"deviceId"`
}

// DeviceVO 返回给前端的精简设备信息
type DeviceVO struct {
	Name       string `json:"name"`
	State      int    `json:"state"`
	FinishTime any    `json:"finishTime"`
}

// DeviceResult 返回给前端的设备列表
type DeviceResult struct {
	Total int        `json:"total"`
	Items []DeviceVO `json:"items"`
}
