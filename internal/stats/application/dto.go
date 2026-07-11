package application

import "github.com/domye/campus/internal/stats/domain"

// ---------- Command / Query ----------

type (
	LoginLogQuery     = domain.LoginLogQuery
	OperationLogQuery = domain.OperationLogQuery
)

// ---------- 领域响应别名 ----------

type (
	SummaryResponse = domain.SummaryResponse
	DailyCount      = domain.DailyCount
	PathCount       = domain.PathCount
	LoginLogRow     = domain.LoginLogRow
	OperationLogRow = domain.OperationLogRow
)
