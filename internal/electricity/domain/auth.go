package domain

// HasCode 响应码接口（用于泛型约束）
type HasCode interface {
	GetCode() int
}
