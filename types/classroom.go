package types

// ValidTimeSlots 合法的 timeSlot 取值
var ValidTimeSlots = map[string]bool{
	"1-2":  true,
	"3-4":  true,
	"5-6":  true,
	"7-8":  true,
	"1-4":  true,
	"5-8":  true,
	"9-11": true,
	"1-11": true,
}

// CompoundTimeSlot 复合时间段映射：输入值 → 内部查询参数 + 附加检查节次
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

// ClassroomFreeRequest 空教室查询请求
type ClassroomFreeRequest struct {
	XQMC      string `form:"XQMC" binding:"required"`      // 校区名
	LHMC      string `form:"LHMC" binding:"required"`      // 楼栋名
	QueryDate string `form:"queryDate" binding:"required"` // 日期，如 2026-06-20
	TimeSlot  string `form:"timeSlot" binding:"required"`  // 时间段 1-2/3-4/5-6/7-8/9-10/11-12/1-4/5-8
	ZWS       int    `form:"ZWS"`                          // 座位数（可选，0 表示不限）
}

// ExternalClassroomResponse 外部 API 完整响应（client 层使用）
type ExternalClassroomResponse struct {
	Total int                    `json:"total"`
	Rows  []ExternalClassroomRow `json:"rows"`
}

// ExternalClassroomRow 外部 API 教室行
type ExternalClassroomRow struct {
	JSLXM     string         `json:"JSLXM"`
	XQMC      string         `json:"XQMC"`
	JSYT      any            `json:"JSYT"`
	SFKY      string         `json:"SFKY"`
	KSZWS     string         `json:"KSZWS"`
	TimeSlots map[string]int `json:"timeSlots"`
	JSLBMC    string         `json:"JSLBMC"`
	LHMC      string         `json:"LHMC"`
	IsFree    bool           `json:"isFree"`
	ZWS       string         `json:"ZWS"`
	YXZWS     string         `json:"YXZWS"`
	SZLC      any            `json:"SZLC"`
	JSMC      string         `json:"JSMC"`
	JSH       string         `json:"JSH"`
}

// ClassroomRow 精简后的教室信息
type ClassroomRow struct {
	ZWS  string `json:"ZWS"`
	JSMC string `json:"JSMC"`
}
