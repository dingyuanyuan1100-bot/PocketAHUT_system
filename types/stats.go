package types

import "github.com/domye/campus/internal/stats/domain"

// ---------- 请求参数 ----------

type (
	LoginLogQuery     = domain.LoginLogQuery
	OperationLogQuery = domain.OperationLogQuery
)

// ---------- 响应结构 ----------

type (
	SummaryResponse = domain.SummaryResponse
	DailyCount      = domain.DailyCount
	PathCount       = domain.PathCount
	LoginLogRow     = domain.LoginLogRow
	OperationLogRow = domain.OperationLogRow
)
