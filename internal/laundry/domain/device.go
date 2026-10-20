package domain

// LaundryDeviceQueryRequest 洗衣机查询请求
type LaundryDeviceQueryRequest struct {
	PositionID   string `json:"positionId"`
	CategoryCode string `json:"categoryCode"`
	Page         int    `json:"page"`
	FloorCode    string `json:"floorCode"`
	PageSize     int    `json:"pageSize"`
}

// LaundryDeviceQueryResponse 洗衣机查询响应
type LaundryDeviceQueryResponse struct {
	Code    int                    `json:"code"`
	Message string                 `json:"message"`
	Data    *LaundryDeviceListData `json:"data"`
}

// LaundryDeviceListData 设备列表数据
type LaundryDeviceListData struct {
	Page     int                 `json:"page"`
	PageSize int                 `json:"pageSize"`
	Total    int                 `json:"total"`
	Items    []LaundryDeviceItem `json:"items"`
}

// LaundryDeviceItem 洗衣机设备项
type LaundryDeviceItem struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Imei                string `json:"imei"`
	FloorCode           string `json:"floorCode"`
	State               int    `json:"state"`
	EnableReserve       bool   `json:"enableReserve"`
	ReserveState        int    `json:"reserveState"`
	LastMaintenanceTime any    `json:"lastMaintenanceTime"`
	FinishTime          any    `json:"finishTime"`
	DeviceID            int    `json:"deviceId"`
}

// 洗衣机设备 state 枚举。
const (
	// StateUnknown 上游未返回可识别的状态
	StateUnknown = 0
	// StateIdle 空闲可用
	StateIdle = 1
	// StateBusy 使用中
	StateBusy = 2
)

// LaundryDeviceVO 返回给前端的精简设备信息
type LaundryDeviceVO struct {
	Name string `json:"name"`
	State      int `json:"state"`
	FinishTime any `json:"finishTime"`
}

// LaundryDeviceResult 返回给前端的设备列表
type LaundryDeviceResult struct {
	// Floor 本次查询的楼层（1 起），前端据此做上下楼层切换
	Floor string            `json:"floor"`
	Total int               `json:"total"`
	Items []LaundryDeviceVO `json:"items"`
}
