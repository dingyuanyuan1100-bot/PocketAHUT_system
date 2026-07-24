package perfmetrics

// ---------- 桶定义 ----------

type counters struct {
	requestCount   int64
	successCount   int64
	errorCount     int64
	totalLatencyMs int64
}

// ---------- 查询结果类型 ----------

// SummaryResponse 全量概览响应
type SummaryResponse struct {
	TotalRequests int64         `json:"total_requests"`
	TotalSuccess  int64         `json:"total_success"`
	TotalErrors   int64         `json:"total_errors"`
	SuccessRate   float64       `json:"success_rate"`
	AvgLatencyMs  int64         `json:"avg_latency_ms"`
	ErrorRate     float64       `json:"error_rate"`
	Paths         []PathSummary `json:"paths"`
	Modules       []ModSummary  `json:"modules"`
}

// PathSummary 单路径汇总
type PathSummary struct {
	Name               string    `json:"name"`
	Module             string    `json:"module"`
	RequestCount       int64     `json:"request_count"`
	SuccessRate        float64   `json:"success_rate"`
	AvgLatencyMs       int64     `json:"avg_latency_ms"`
	RecentSuccessRates []float64 `json:"recent_success_rates,omitempty"`
}

// ModSummary 单模块汇总
type ModSummary struct {
	Name               string    `json:"name"`
	RequestCount       int64     `json:"request_count"`
	SuccessRate        float64   `json:"success_rate"`
	AvgLatencyMs       int64     `json:"avg_latency_ms"`
	RecentSuccessRates []float64 `json:"recent_success_rates,omitempty"`
}

// DetailResponse 单路径/模块时序详情
type DetailResponse struct {
	Name      string        `json:"name"`
	Dimension string        `json:"dimension"`
	Module    string        `json:"module,omitempty"`
	Series    []BucketPoint `json:"series"`
}

// BucketPoint 时序桶数据点
type BucketPoint struct {
	Ts           int64   `json:"ts"`
	RequestCount int64   `json:"request_count"`
	SuccessCount int64   `json:"success_count"`
	ErrorCount   int64   `json:"error_count"`
	SuccessRate  float64 `json:"success_rate"`
	AvgLatencyMs int64   `json:"avg_latency_ms"`
}

// MonitoredPathItem Admin 受控路径列表项
type MonitoredPathItem struct {
	ID      int    `json:"id"`
	Path    string `json:"path"`
	Enabled bool   `json:"enabled"`
	Visible bool   `json:"visible"`
	Note    string `json:"note,omitempty"`
}

// MonitoredPathInput 创建/更新受控路径请求
type MonitoredPathInput struct {
	Path    string `json:"path" binding:"required"`
	Enabled *bool  `json:"enabled"`
	Visible *bool  `json:"visible"`
	Note    string `json:"note"`
}
