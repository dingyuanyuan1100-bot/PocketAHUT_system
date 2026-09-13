package interfaces

import (
	"github.com/domye/campus/internal/jwxt/application"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// Handler 教务系统 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建教务系统 HTTP 处理器
func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

// querySchedule 公共实体课表查询响应：调用 service 并返回结构化结果。
func (h *Handler) querySchedule(c *gin.Context, fn func() ([]application.JwxtScheduleTableItem, error)) {
	items, err := fn()
	if err != nil {
		response.FailUpstream(c, err, "查询失败")
		return
	}
	response.Success(c, items)
}
