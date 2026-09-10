package interfaces

import (
	"github.com/domye/campus/internal/mail"
)

// Handler 用户领域 HTTP 处理器。
type Handler struct {
	svc     service
	mailSvc *mail.Service
}

// NewHandler 创建用户领域 HTTP 处理器。
func NewHandler(svc service, mailSvc *mail.Service) *Handler {
	return &Handler{
		svc:     svc,
		mailSvc: mailSvc,
	}
}
