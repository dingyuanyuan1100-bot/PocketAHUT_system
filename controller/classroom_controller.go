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
// @Param timeSlot query string false "时间段 (1-2, 3-4, 5-6, 7-8, 9-10, 11-12)，与session二选一"
// @Param session query string false "时段 (上午, 下午, 晚上, 全天)，与timeSlot二选一"
// @Param ZWS query int false "座位数 (可选)"
// @Success 200 {object} common.Response{data=[]types.ClassroomRow}
// @Router /classroom/free [get]
func (h *ClassroomHandler) GetFreeClassrooms(c *gin.Context) {
	var req types.ClassroomFreeRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	// timeSlot 和 session 二选一
	hasTimeSlot := req.TimeSlot != ""
	hasSession := req.Session != ""
	if !hasTimeSlot && !hasSession {
		common.Fail(c, 400, "参数错误: timeSlot 和 session 必须传入一个")
		return
	}
	if hasTimeSlot && hasSession {
		common.Fail(c, 400, "参数错误: timeSlot 和 session 不能同时传入")
		return
	}
	// 校验 session 值
	if hasSession && !types.ValidSessions[req.Session] {
		common.Fail(c, 400, "参数错误: 不支持的 session，仅支持 上午、下午、晚上、全天")
		return
	}

	rows, err := h.service.QueryFree(&req)
	if err != nil {
		common.Fail(c, 400, err.Error())
		return
	}

	common.Success(c, rows)
}
