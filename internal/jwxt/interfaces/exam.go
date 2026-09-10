package interfaces

import (
	"github.com/domye/campus/internal/jwxt/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// GetJwxtExamSchedule godoc
// @Summary 查询考试安排
// @Description 查询教务系统考试安排
// @Tags 教务系统
// @Security BearerAuth
// @Param semester query string false "开课学期，如 2024-2025-1"
// @Success 200 {object} response.Response{data=[]application.JwxtExamScheduleResponse}
// @Failure 400 {object} response.Response "参数错误或查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /jwxt/exam [get]
func (h *Handler) GetJwxtExamSchedule(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req application.JwxtExamScheduleRequest
	if !httputil.BindQuery(c, &req) {
		return
	}
	grade, err := h.svc.GetJwxtExamSchedule(c.Request.Context(), userID, req)
	if err != nil {
		response.FailUpstream(c, err, "查询失败")
		return
	}
	response.Success(c, grade)
}
