package application

// ---------- 桶定义 ----------

type counters struct {
	requestCount   int64
	successCount   int64
	errorCount     int64
	totalLatencyMs int64
}

// plus 返回两个计数器逐字段相加的结果。
func (c counters) plus(o counters) counters {
	c.requestCount += o.requestCount
	c.successCount += o.successCount
	c.errorCount += o.errorCount
	c.totalLatencyMs += o.totalLatencyMs
	return c
}

// newCounters 由散列字段构造计数器。
func newCounters(requestCount, successCount, errorCount, totalLatencyMs int64) counters {
	return counters{
		requestCount:   requestCount,
		successCount:   successCount,
		errorCount:     errorCount,
		totalLatencyMs: totalLatencyMs,
	}
}

// pathHour 内部聚合键：路径 + 小时
type pathHour struct {
	path string
	hour int64
}
