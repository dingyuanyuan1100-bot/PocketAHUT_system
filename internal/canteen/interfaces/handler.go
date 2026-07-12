package interfaces

import (
	"github.com/domye/campus/internal/canteen/application"
)

// Handler 食堂管理 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建食堂管理处理器
func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}
