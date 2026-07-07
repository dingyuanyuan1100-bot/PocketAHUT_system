package controller

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/service"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

type ClassroomHandler struct {
	service *service.ClassroomService
}

func NewClassroomHandler(s *service.ClassroomService) *ClassroomHandler {
	return &ClassroomHandler{service: s}
}

// GetFreeClassrooms godoc
// @Summary 查询空教室
// @Description 根据校区、楼栋、日期、时间段和座位数查询空教室
// @Tags 空教室
// @Security BearerAuth
// @Param XQMC query string true "校区名"
// @Param LHMC query string true "楼栋名"
// @Param queryDate query string true "日期 (格式: 2026-06-20)"
// @Param timeSlot query string true "时间段 (1-2, 3-4, 5-6, 7-8, 1-4, 5-8, 9-11, 1-11)"
// @Param ZWS query int false "座位数 (可选)"
// @Success 200 {object} common.Response{data=[]types.ClassroomRow}
// @Failure 400 {object} common.Response "参数错误"
// @Router /classroom/free [get]
func (h *ClassroomHandler) GetFreeClassrooms(c *gin.Context) {
	var req types.ClassroomFreeRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	rows, appErr := h.service.QueryFree(&req)
	if appErr != nil {
		common.FailWithError(c, appErr)
		return
	}

	common.Success(c, rows)
}
