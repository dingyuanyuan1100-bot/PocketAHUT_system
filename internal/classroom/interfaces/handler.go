package interfaces

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/internal/classroom/application"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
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
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	rows, appErr := h.svc.QueryFree(&req)
	if appErr != nil {
		common.FailWithError(c, appErr)
		return
	}
	common.Success(c, rows)
}
