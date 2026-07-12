package interfaces

import (
	"github.com/domye/campus/internal/dorm/application"
)

// Handler 宿舍领域 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建宿舍领域处理器
func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}
