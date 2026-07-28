package interfaces

import (
	"github.com/domye/campus/internal/classroom/application"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
)

// ServiceInterface 空教室业务接口，便于测试 mock
type ServiceInterface interface {
	QueryFree(req *application.FreeRequest) ([]application.FreeRow, *apperror.AppError)
}

// Handler 空教室 HTTP 处理器
type Handler struct {
	svc ServiceInterface
}

// NewHandler 创建空教室处理器
func NewHandler(s ServiceInterface) *Handler {
	return &Handler{svc: s}
}

// GetFreeClassrooms godoc
// @Summary 查询空教室
// @Description 根据校区/教学楼/日期/时间段查询空教室
// @Tags 空教室
// @Security BearerAuth
// @Param XQMC query string true "校区名称"
// @Param LHMC query string true "教学楼名称"
// @Param queryDate query string true "查询日期，如 2025-06-15"
// @Param timeSlot query string true "时间段，可选: 1-2, 3-4, 5-6, 7-8, 1-4, 5-8, 9-11, 1-11" Enums(1-2, 3-4, 5-6, 7-8, 1-4, 5-8, 9-11, 1-11)
// @Param ZWS query int false "座位数"
// @Success 200 {object} response.Response{data=[]application.FreeRow}
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "未登录"
// @Router /classroom/free [get]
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
