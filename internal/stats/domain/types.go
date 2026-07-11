package domain

// ---------- 请求参数 ----------

// PaginationQuery 分页参数
type PaginationQuery struct {
	Page int
	Size int
}

// LoginLogQuery 登录日志查询参数
type LoginLogQuery struct {
	Page      int
	Size      int
	UserID    string
	Success   *int
	Type      int
	StartDate string
	EndDate   string
}

// OperationLogQuery 操作日志查询参数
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

// SummaryResponse 统计数据总览
type SummaryResponse struct {
	TodayRequests  int64        `json:"today_requests"`
	TodayUsers     int64        `json:"today_users"`
	TodayIPs       int64        `json:"today_ips"`
	Hourly         []int64      `json:"hourly"`
	WeeklyRequests []DailyCount `json:"weekly_requests"`
	TopPaths       []PathCount  `json:"top_paths"`
}

// DailyCount 单日请求数统计
type DailyCount struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

// PathCount 路径统计
type PathCount struct {
	Path  string `json:"path"`
	Count int64  `json:"count"`
}

// LoginLogRow 登录日志行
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

// OperationLogRow 操作日志行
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
