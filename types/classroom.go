package types

const (
	SessionMorning   = "上午"
	SessionAfternoon = "下午"
	SessionEvening   = "晚上"
	SessionAllDay    = "全天"
)

// ValidTimeSlots 合法的 timeSlot 取值
var ValidTimeSlots = map[string]bool{
	"1-2":   true,
	"3-4":   true,
	"5-6":   true,
	"7-8":   true,
	"9-10":  true,
	"11-12": true,
}

// ValidSessions 合法的 session 取值
var ValidSessions = map[string]bool{
	SessionMorning:   true,
	SessionAfternoon: true,
	SessionEvening:   true,
	SessionAllDay:    true,
}

// SessionToTimeSlot 时段 → 内部查询用的 timeSlot
var SessionToTimeSlot = map[string]string{
	SessionMorning:   "1-2",
	SessionAfternoon: "5-6",
	SessionEvening:   "9-10",
	SessionAllDay:    "1-2", // 全天查第一段，然后检查其余所有时段
}

// SessionCheckPeriods 时段 → 需要检查是否空闲的附加节次
var SessionCheckPeriods = map[string][]string{
	SessionMorning:   {"03", "04"},
	SessionAfternoon: {"07", "08"},
	SessionEvening:   {"11", "12"},
	SessionAllDay:    {"03", "04", "05", "06", "07", "08", "09", "10", "11", "12"},
}

// ClassroomFreeRequest 空教室查询请求
type ClassroomFreeRequest struct {
	XQMC      string `form:"XQMC" binding:"required"`      // 校区名
	LHMC      string `form:"LHMC" binding:"required"`      // 楼栋名
	QueryDate string `form:"queryDate" binding:"required"` // 日期，如 2026-06-20
	TimeSlot  string `form:"timeSlot"`                     // 时间段 1-2/3-4/5-6/7-8/9-10/11-12（与session二选一）
	Session   string `form:"session"`                      // 时段 上午/下午/晚上/全天（与timeSlot二选一）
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
