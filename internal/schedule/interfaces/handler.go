package interfaces

import (
	"github.com/domye/campus/internal/schedule/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// Handler 定时任务 HTTP 处理器
type Handler struct {
	taskConfigSvc *application.TaskConfigService
}

// requireBoundEmail 检查当前用户是否已绑定邮箱，未绑定时直接写入 HTTP 错误响应。
func (h *Handler) requireBoundEmail(c *gin.Context, userID int) bool {
	bound, err := h.taskConfigSvc.HasBoundEmail(c.Request.Context(), userID)
	if err != nil || !bound {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, "请先绑定邮箱"))
		return false
	}
	return true
}

// NewHandler 创建定时任务处理器
func NewHandler(taskConfigSvc *application.TaskConfigService) *Handler {
	return &Handler{taskConfigSvc: taskConfigSvc}
}

// ListTasks 获取当前用户所有任务配置
// @Summary 获取当前用户所有任务配置
// @Tags 定时任务
// @Security BearerAuth
// @Success 200 {object} response.Response{data=application.ListTasksResponse}
// @Router /user/tasks [get]
func (h *Handler) ListTasks(c *gin.Context) {
	userID, ok := middleware.MustGetUserIDInt(c)
	if !ok {
		return
	}

	tasks, err := h.taskConfigSvc.ListTasks(c.Request.Context(), userID)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, "查询失败"))
		return
	}

	// 返回任务列表成功响应
	response.Success(c, tasks)
}

// UpsertElectricityTask 创建或更新电费提醒任务配置
// @Summary 创建或更新电费提醒任务配置
// @Tags 定时任务
// @Security BearerAuth
// @Param body body application.UpsertElectricityRequest true "请求参数"
// @Success 200 {object} response.Response
// @Router /user/tasks/electricity [put]
func (h *Handler) UpsertElectricityTask(c *gin.Context) {
	userID, ok := middleware.MustGetUserIDInt(c)
	if !ok {
		return
	}

	// 请求数据绑定到dto
	var req application.UpsertElectricityRequest
	if !httputil.BindJSON(c, &req) {
		return
	}
	if req.Enabled && !h.requireBoundEmail(c, userID) {
		return
	}

	if err := h.taskConfigSvc.UpsertElectricityTask(c.Request.Context(), userID, req); err != nil {
		response.FailWithError(c, apperror.AsAppError(err))
		return
	}

	response.Success(c, nil)
}

// UpsertGradeTask 创建或更新成绩提醒任务配置
// @Summary 创建或更新成绩提醒任务配置
// @Tags 定时任务
// @Security BearerAuth
// @Param body body application.UpsertGradeRequest true "请求参数"
// @Success 200 {object} response.Response
// @Router /user/tasks/grade [put]
func (h *Handler) UpsertGradeTask(c *gin.Context) {
	userID, ok := middleware.MustGetUserIDInt(c)
	if !ok {
		return
	}

	// 构造更新请求dto
	var req application.UpsertGradeRequest
	if !httputil.BindJSON(c, &req) {
		return
	}

	if req.Enabled && !h.requireBoundEmail(c, userID) {
		return
	}

	if err := h.taskConfigSvc.UpsertGradeTask(c.Request.Context(), userID, req); err != nil {
		response.FailWithError(c, apperror.AsAppError(err))
		return
	}

	response.Success(c, nil)
}

// DeleteTask 删除指定类型的任务配置
// @Summary 删除指定类型的任务配置
// @Tags 定时任务
// @Security BearerAuth
// @Param taskType path string true "任务类型: electricity/grade"
// @Success 200 {object} response.Response
// @Router /user/tasks/{taskType} [delete]
func (h *Handler) DeleteTask(c *gin.Context) {
	userID, ok := middleware.MustGetUserIDInt(c)
	if !ok {
		return
	}

	taskType := c.Param("taskType")
	if err := h.taskConfigSvc.DeleteTask(c.Request.Context(), userID, taskType); err != nil {
		response.FailWithError(c, apperror.AsAppError(err))
		return
	}

	response.Success(c, nil)
}
