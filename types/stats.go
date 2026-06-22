package types

// ---------- 请求参数 ----------

type PaginationQuery struct {
	Page int `form:"page" binding:"min=1"`
	Size int `form:"size" binding:"min=1,max=100"`
}

type LoginLogQuery struct {
	PaginationQuery
	UserID    string `form:"user_id"`
	Success   *int   `form:"success"`
	Type      int    `form:"type"`
	StartDate string `form:"start_date"`
	EndDate   string `form:"end_date"`
}

type OperationLogQuery struct {
	PaginationQuery
	UserID    string `form:"user_id"`
	Action    string `form:"action"`
	Success   *int   `form:"success"`
	Type      int    `form:"type"`
	StartDate string `form:"start_date"`
	EndDate   string `form:"end_date"`
}

// ---------- 响应结构 ----------

type SummaryResponse struct {
	TodayRequests  int64            `json:"today_requests"`
	TodayUsers     int64            `json:"today_users"`
	TodayIPs       int64            `json:"today_ips"`
	Hourly         []int64          `json:"hourly"`
	WeeklyRequests []DailyCount     `json:"weekly_requests"`
	TopPaths       []PathCount      `json:"top_paths"`
	TopIPs         []IPCount        `json:"top_ips"`
}

// DailyCount 单日请求数统计
type DailyCount struct {
	Date  string `json:"date"`  // 2006-01-02
	Count int64  `json:"count"`
}

type PathCount struct {
	Path  string `json:"path"`
	Count int64  `json:"count"`
}

type IPCount struct {
	IP    string `json:"ip"`
	Count int64  `json:"count"`
}

type UserStatsRow struct {
	UserID       string   `json:"user_id"`
	Username     string   `json:"username"`
	RequestCount int64    `json:"request_count"`
	Paths        []string `json:"paths"`
	LastRequest  string   `json:"last_request"`
}

type IPStatsRow struct {
	IP           string   `json:"ip"`
	RequestCount int64    `json:"request_count"`
	Paths        []string `json:"paths"`
	UserIDs      []string `json:"user_ids"`
	LastRequest  string   `json:"last_request"`
}

type HotIPRow struct {
	IP        string `json:"ip"`
	Requests  int64  `json:"requests"`
	Threshold int64  `json:"threshold"`
	Risk      string `json:"risk"`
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

type PaginatedResponse struct {
	Total int64       `json:"total"`
	Rows  interface{} `json:"rows"`
}
