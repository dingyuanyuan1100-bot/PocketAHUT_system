package interfaces

import (
	"github.com/domye/campus/internal/classroom/application"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
)

// Handler 空教室 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建空教室处理器
func NewHandler(s *application.Service) *Handler {
	return &Handler{svc: s}
}

// GetFreeClassrooms 查询空教室
func (h *Handler) GetFreeClassrooms(c *gin.Context) {
	var req application.FreeRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	rows, appErr := h.svc.QueryFree(&req)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, rows)
}
