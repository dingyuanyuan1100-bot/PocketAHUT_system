package interfaces

import (
	"github.com/domye/campus/internal/mail"
	"github.com/domye/campus/internal/user/application"
	"github.com/domye/campus/internal/user/domain"
)

// Handler 用户领域 HTTP 处理器。
type Handler struct {
	svc     *application.Service
	mailSvc *mail.Service
	binders map[string]domain.SystemBinder
}

// NewHandler 创建用户领域 HTTP 处理器。
func NewHandler(svc *application.Service, mailSvc *mail.Service, binders map[string]domain.SystemBinder) *Handler {
	return &Handler{
		svc:     svc,
		mailSvc: mailSvc,
		binders: binders,
	}
}

func (h *Handler) binder(sysCode string) domain.SystemBinder {
	if h.binders == nil {
		return nil
	}
	return h.binders[sysCode]
}
