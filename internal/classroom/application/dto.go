package application

// FreeRequest 空教室查询请求
type FreeRequest struct {
	XQMC      string `form:"XQMC" binding:"required"`
	LHMC      string `form:"LHMC" binding:"required"`
	QueryDate string `form:"queryDate" binding:"required"`
	TimeSlot  string `form:"timeSlot" binding:"required"`
	ZWS       int    `form:"ZWS"`
}

// FreeRow 精简后的教室信息
type FreeRow struct {
	ZWS  string `json:"ZWS"`
	JSMC string `json:"JSMC"`
}
