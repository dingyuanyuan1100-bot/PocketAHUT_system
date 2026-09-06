package interfaces

import (
	"errors"

	"github.com/domye/campus/internal/schedule/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Handler 定时任务 HTTP 处理器
type Handler struct {
	scheduler     *application.Scheduler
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
func NewHandler(s *application.Scheduler, taskConfigSvc *application.TaskConfigService) *Handler {
	return &Handler{scheduler: s, taskConfigSvc: taskConfigSvc}
}

// ListTasks 获取当前用户所有任务配置
// @Summary 获取当前用户所有任务配置
// @Tags 定时任务
// @Security BearerAuth
// @Success 200 {object} response.Response{data=application.ListTasksResponse}
// @Router /user/tasks [get]
func (h *Handler) ListTasks(c *gin.Context) {
	// 从中间件获取UserID
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, "用户ID格式错误"))
		return
	}

	tasks, err := h.taskConfigSvc.ListTasks(c.Request.Context(), userID)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeInternal, "查询失败", err))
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
	// 从中间件获取 UserID
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, "用户ID格式错误"))
		return
	}

	// 请求数据绑定到dto
	var req application.UpsertElectricityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if req.Enabled && !h.requireBoundEmail(c, userID) {
		return
	}

	if err := h.taskConfigSvc.UpsertElectricityTask(c.Request.Context(), userID, req); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeInternal, "保存失败", err))
		return
	}
	// 刷新调度器任务队列
	if !h.refreshTask(c, userID, userDB.TaskTypeElectricity) {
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
	// 从中间件获取 UserID
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, "用户ID格式错误"))
		return
	}

	// 构造更新请求dto
	var req application.UpsertGradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	if req.Enabled && !h.requireBoundEmail(c, userID) {
		return
	}

	if err := h.taskConfigSvc.UpsertGradeTask(c.Request.Context(), userID, req); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeInternal, "保存失败", err))
		return
	}
	if !h.refreshTask(c, userID, userDB.TaskTypeGrade) {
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
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, "用户ID格式错误"))
		return
	}

	taskType := c.Param("taskType")
	if !userDB.IsValidTaskType(taskType) {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, "无效的任务类型"))
		return
	}

	cfg, err := h.taskConfigSvc.GetTaskConfig(c.Request.Context(), userID, taskType)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeInternal, "删除失败", err))
		return
	}

	if err := h.taskConfigSvc.DeleteTask(c.Request.Context(), userID, taskType); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeInternal, "删除失败", err))
		return
	}
	if h.scheduler != nil && cfg != nil {
		h.scheduler.RemoveTask(cfg.ID)
	}

	response.Success(c, nil)
}

// refreshTask 在配置保存成功后同步刷新内存调度队列，在任何配置更新后必须被调用
func (h *Handler) refreshTask(c *gin.Context, userID int, taskType string) bool {
	if h.scheduler == nil {
		return true
	}
	// 轻量 ID 查询替代全模型 GetTaskConfig,RefreshTask 内部再按 ID 加载调度投影
	cfgID, err := h.taskConfigSvc.GetTaskConfigID(c.Request.Context(), userID, taskType)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeInternal, "刷新调度任务失败", err))
		return false
	}
	if err := h.scheduler.RefreshTask(c.Request.Context(), cfgID); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeInternal, "刷新调度任务失败", err))
		return false
	}
	return true
}
