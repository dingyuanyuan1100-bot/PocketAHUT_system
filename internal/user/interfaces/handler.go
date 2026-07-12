package interfaces

import (
	"github.com/domye/campus/internal/mail"
	userApp "github.com/domye/campus/internal/user/application"
)

// Handler 用户领域 HTTP 处理器。
type Handler struct {
	svc     *userApp.Service
	mailSvc *mail.Service
}

// NewHandler 创建用户领域 HTTP 处理器。
func NewHandler(svc *userApp.Service, mailSvc *mail.Service) *Handler {
	return &Handler{
		svc:     svc,
		mailSvc: mailSvc,
	}
}
