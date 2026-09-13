package application

// ---------- 请求 DTO ----------

// SaveEventRequest 创建/更新校历活动请求
type SaveEventRequest struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	StartDate string `json:"start_date"` // YYYY-MM-DD
	EndDate   string `json:"end_date"`   // YYYY-MM-DD（含），单日=StartDate
	Status    string `json:"status"`     // draft / published
}

// ---------- 响应 DTO ----------

// CalendarVO 校历活动视图
type CalendarVO struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Status    string `json:"status"`
}
