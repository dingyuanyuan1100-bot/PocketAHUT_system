package interfaces

import (
	"github.com/domye/campus/internal/dorm/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// ---------- 晚寝签到 ----------

// GetDormTaskInfo godoc
// @Summary 获取宿舍任务信息
// @Description 获取宿舍签到任务的详细信息
// @Tags 宿舍
// @Security BearerAuth
// @Success 200 {object} response.Response{data=application.DormTaskInfo}
// @Failure 401 {object} response.Response "未登录"
// @Router /dorm/task [get]
func (h *Handler) GetDormTaskInfo(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUnauthorized, "未登录"))
		return
	}

	result, appErr := h.svc.GetDormTaskInfo(c.Request.Context(), userID)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	// 显式引用 application.DormTaskInfo 以便 swag 解析注释中的类型引用
	var _ *application.DormTaskInfo = result
	response.Success(c, result)
}

// GetDormSignStatus godoc
// @Summary 获取当日签到状态
// @Description 获取当日签到状态（taskId/日期/taskType 均由后端内部确定）
// @Tags 宿舍
// @Security BearerAuth
// @Success 200 {object} response.Response{data=application.DormSignStatus}
// @Failure 401 {object} response.Response "未登录"
// @Router /dorm/sign-status [get]
func (h *Handler) GetDormSignStatus(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUnauthorized, "未登录"))
		return
	}

	result, appErr := h.svc.GetDormSignStatus(c.Request.Context(), userID)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	// 显式引用 application.DormSignStatus 以便 swag 解析注释中的类型引用
	var _ *application.DormSignStatus = result
	response.Success(c, result)
}

// GetDormSignRecords godoc
// @Summary 获取签到记录
// @Description 获取宿舍签到记录列表（仅返回日期与签到状态）
// @Tags 宿舍
// @Security BearerAuth
// @Success 200 {object} response.Response{data=[]application.DormSignRecordItem}
// @Failure 401 {object} response.Response "未登录"
// @Router /dorm/sign-records [get]
func (h *Handler) GetDormSignRecords(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUnauthorized, "未登录"))
		return
	}

	result, appErr := h.svc.GetDormSignRecords(c.Request.Context(), userID)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	// 显式引用 application.DormSignRecordItem 以便 swag 解析注释中的类型引用
	var _ []application.DormSignRecordItem = result
	response.Success(c, result)
}

// DoDormSign godoc
// @Summary 执行宿舍签到
// @Description 执行宿舍签到，自动获取任务信息并完成签到
// @Tags 宿舍
// @Security BearerAuth
// @Success 200 {object} response.Response{data=string}
// @Failure 401 {object} response.Response "未登录"
// @Failure 502 {object} response.Response "上游操作结果未知，请确认实际状态后再重试"
// @Router /dorm/sign [post]
func (h *Handler) DoDormSign(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUnauthorized, "未登录"))
		return
	}

	result, appErr := h.svc.DoDormSign(c.Request.Context(), userID)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}

	if result.Success {
		response.Success(c, result.Msg)
	} else {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeUpstreamError, result.Msg, nil))
	}
}
