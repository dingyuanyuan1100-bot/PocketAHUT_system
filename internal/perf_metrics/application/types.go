package application

// ---------- 桶定义 ----------

type counters struct {
	requestCount   int64
	successCount   int64
	errorCount     int64
	totalLatencyMs int64
}

// pathHour 内部聚合键：路径 + 小时
type pathHour struct {
	path string
	hour int64
}
