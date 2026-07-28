package application

// ---------- 桶定义 ----------

type counters struct {
	requestCount   int64
	successCount   int64
	errorCount     int64
	totalLatencyMs int64
}

// ---------- 每小时聚合类型 ----------

type pathHour struct {
	path string
	hour int64
}

// HourlyBucket 一个小时窗口聚合数据
type HourlyBucket struct {
	Hour         int64   `json:"hour"`          // Unix 时间戳（桶起始）
	RequestCount int     `json:"request_count"`
	SuccessCount int     `json:"success_count"`
	AvgLatencyMs float64 `json:"avg_latency_ms"`
}

// HourlyPath 单个接口的每小时聚合
type HourlyPath struct {
	Path          string          `json:"path"`
	Note          string          `json:"note,omitempty"`
	RequestCount  int             `json:"request_count"`
	SuccessCount  int             `json:"success_count"`
	ErrorCount    int             `json:"error_count"`
	AvgLatencyMs  float64         `json:"avg_latency_ms"`
	SuccessRate   float64         `json:"success_rate"`
	Status        string          `json:"status"` // ok / warning / error
	HourlyBuckets []HourlyBucket  `json:"hourly_buckets"` // 近24小时每小时段
}

// HourlySummaryResponse 每小时聚合结果
type HourlySummaryResponse struct {
	TotalCount   int          `json:"total_count"`
	OkCount      int          `json:"ok_count"`      // 成功率>=95%
	WarningCount int          `json:"warning_count"` // 成功率80-95%
	ErrorCount   int          `json:"error_count"`   // 成功率<80%
	Paths        []HourlyPath `json:"paths"`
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
