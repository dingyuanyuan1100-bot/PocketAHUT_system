package domain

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
