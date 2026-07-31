package application

// ---------- 桶定义 ----------

type counters struct {
	requestCount   int64
	successCount   int64
	errorCount     int64
	totalLatencyMs int64
}

// pathHour 内部聚合键：路径 + 小时
// 设计原因：仅 application 内部使用的聚合中间结构，不属于对外领域模型。
type pathHour struct {
	path string
	hour int64
}
