package domain

// HasCode 响应码接口（用于泛型约束）
type HasCode interface {
	GetCode() int
}

// ElectricityLoginResult 电费系统登录结果
type ElectricityLoginResult struct {
	Success bool              `json:"success"`
	Code    int               `json:"code"`
	Msg     string            `json:"msg"`
	Cookies map[string]string `json:"cookies,omitempty"`
}
