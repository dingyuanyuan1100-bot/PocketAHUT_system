package application

import "github.com/domye/campus/internal/status/domain"

// ---------- Command / Query ----------

type (
	LoginLogQuery     = domain.LoginLogQuery
	OperationLogQuery = domain.OperationLogQuery
)

// ---------- 领域响应别名 ----------

type (
	LoginLogRow     = domain.LoginLogRow
	OperationLogRow = domain.OperationLogRow
)
