package types

// PaginatedRows 统一分页响应
type PaginatedRows struct {
	Total int64 `json:"total"`
	Rows  any   `json:"rows"`
}
