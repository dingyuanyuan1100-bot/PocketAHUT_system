package stats

// ---------- 请求参数 ----------

type LoginLogQuery struct {
	Page      int
	Size      int
	UserID    string
	Success   *int
	Type      int
	StartDate string
	EndDate   string
}

type OperationLogQuery struct {
	Page      int
	Size      int
	UserID    string
	Action    string
	Success   *int
	Type      int
	StartDate string
	EndDate   string
}

// ---------- 响应结构 ----------

type SummaryResponse struct {
	TodayRequests  int64        `json:"today_requests"`
	TodayUsers     int64        `json:"today_users"`
	TodayIPs       int64        `json:"today_ips"`
	Hourly         []int64      `json:"hourly"`
	WeeklyRequests []DailyCount `json:"weekly_requests"`
	TopPaths       []PathCount  `json:"top_paths"`
}

type DailyCount struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

type PathCount struct {
	Path  string `json:"path"`
	Count int64  `json:"count"`
}

type LoginLogRow struct {
	ID         int64  `json:"id"`
	UserID     string `json:"user_id"`
	Username   string `json:"username"`
	IP         string `json:"ip"`
	UserAgent  string `json:"user_agent"`
	Type       int    `json:"type"`
	Success    int    `json:"success"`
	FailReason string `json:"fail_reason"`
	CreatedAt  string `json:"created_at"`
}

type OperationLogRow struct {
	ID           int64  `json:"id"`
	UserID       string `json:"user_id"`
	Username     string `json:"username"`
	IP           string `json:"ip"`
	Type         int    `json:"type"`
	Action       string `json:"action"`
	Detail       string `json:"detail"`
	Success      int    `json:"success"`
	ErrorMessage string `json:"error_message,omitempty"`
	CreatedAt    string `json:"created_at"`
}
