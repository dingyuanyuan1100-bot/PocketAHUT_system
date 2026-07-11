package domain

// ClassroomFreeRequest 空教室查询请求
type ClassroomFreeRequest struct {
	XQMC      string `form:"XQMC" binding:"required"`      // 校区名
	LHMC      string `form:"LHMC" binding:"required"`      // 楼栋名
	QueryDate string `form:"queryDate" binding:"required"` // 日期，如 2026-06-20
	TimeSlot  string `form:"timeSlot" binding:"required"`  // 时间段 1-2/3-4/5-6/7-8/9-10/11-12/1-4/5-8
	ZWS       int    `form:"ZWS"`                          // 座位数（可选，0 表示不限）
}
