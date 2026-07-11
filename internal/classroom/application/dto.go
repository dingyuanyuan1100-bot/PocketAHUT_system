package application

// ValidTimeSlots 合法的 timeSlot 取值
var ValidTimeSlots = map[string]bool{
	"1-2": true, "3-4": true, "5-6": true, "7-8": true,
	"1-4": true, "5-8": true, "9-11": true, "1-11": true,
}

// CompoundTimeSlot 复合时间段映射
type CompoundTimeSlot struct {
	QueryTimeSlot string
	CheckPeriods  []string
}

// CompoundTimeSlots 复合时间段映射表
var CompoundTimeSlots = map[string]CompoundTimeSlot{
	"1-4":  {QueryTimeSlot: "1-2", CheckPeriods: []string{"03", "04"}},
	"5-8":  {QueryTimeSlot: "5-6", CheckPeriods: []string{"07", "08"}},
	"9-11": {QueryTimeSlot: "9-10", CheckPeriods: []string{"11"}},
	"1-11": {QueryTimeSlot: "1-2", CheckPeriods: []string{"03", "04", "05", "06", "07", "08", "09", "10", "11"}},
}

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
