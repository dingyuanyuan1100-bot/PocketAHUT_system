package interfaces

import (
	"net/http"
	"strconv"

	"github.com/domye/campus/internal/scheduler/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/response"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/gin-gonic/gin"
)

// Handler 定时任务 HTTP 处理器
type Handler struct {
	svc                     *application.Scheduler
	userRepo                userDB.UserRepoInterface
	userTaskConfigRepo      userDB.UserTaskConfigRepoInterface
	userTaskElectricityRepo userDB.UserElectricityTaskConfigRepoInterface
	userTaskGradeRepo       userDB.UserGradeTaskConfigRepoInterface
}

// requireBoundEmail 检查当前用户是否已绑定邮箱，未绑定时直接写入 HTTP 错误响应。
func (h *Handler) requireBoundEmail(c *gin.Context, userID int) bool {
	user, err := h.userRepo.GetUserByID(c.Request.Context(), strconv.Itoa(userID))
	if err != nil || user.Email == nil || *user.Email == "" {
		response.Fail(c, http.StatusBadRequest, "请先绑定邮箱")
		return false
	}
	return true
}

// NewHandler 创建定时任务处理器
func NewHandler(s *application.Scheduler, userRepo userDB.UserRepoInterface, userTaskConfigRepo userDB.UserTaskConfigRepoInterface) *Handler {
	return &Handler{svc: s, userRepo: userRepo, userTaskConfigRepo: userTaskConfigRepo}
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
		response.Fail(c, http.StatusBadRequest, "用户ID格式错误")
		return
	}

	// 从数据库查询通用任务列表
	configs, err := h.userTaskConfigRepo.GetTaskConfigsByUserID(c.Request.Context(), userID)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "查询失败")
		return
	}

	// 构造给前端的dto并将数据库数据写入
	tasks := make([]application.TaskConfigResponse, 0, len(configs))
	for _, cfg := range configs {
		tasks = append(tasks, application.TaskConfigResponse{
			TaskType:             cfg.TaskType,
			Enabled:              cfg.Enabled,
			WindowStartMinute:    cfg.WindowStartMinute,
			WindowEndMinute:      cfg.WindowEndMinute,
			CheckIntervalMinutes: cfg.CheckIntervalMinutes,
		})
	}

	// 返回任务列表成功响应
	response.Success(c, application.ListTasksResponse{Tasks: tasks})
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
		response.Fail(c, http.StatusBadRequest,
			"用户ID格式错误")
		return
	}

	if !h.requireBoundEmail(c, userID) {
		return
	}

	// 请求数据绑定到dto
	var req application.UpsertElectricityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest,
			"请求参数错误")
		return
	}

	// 转换请求层DTO到数据库DTO
	update := userDB.UserElectricityTaskUpdate{
		UserID:               userID,
		Enabled:              req.Enabled,
		WindowStartMinute:    req.WindowStartMinute,
		WindowEndMinute:      req.WindowEndMinute,
		CheckIntervalMinutes: req.CheckIntervalMinutes,
		AirRemindThreshold:   req.AirRemindThreshold,
		RoomRemindThreshold:  req.RoomRemindThreshold,
	}

	// 更新落库
	if err := h.userTaskElectricityRepo.UpsertElectricityTask(
		c.Request.Context(),
		update); err != nil {
		response.Fail(c, http.StatusInternalServerError, "保存失败")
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
		response.Fail(c, http.StatusBadRequest, "用户ID格式错误")
		return
	}

	// 构造更新请求dto
	var req application.UpsertGradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}

	if !h.requireBoundEmail(c, userID) {
		return
	}

	update := &userDB.UserGradeTaskUpdate{
		UserID:               userID,
		Enabled:              req.Enabled,
		WindowStartMinute:    req.WindowStartMinute,
		WindowEndMinute:      req.WindowEndMinute,
		CheckIntervalMinutes: req.CheckIntervalMinutes,
	}

	if err := h.userTaskGradeRepo.UpsertGradeTask(c.Request.Context(),
		*update); err != nil {
		response.Fail(c, http.StatusInternalServerError, "保存失败")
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
		response.Fail(c, http.StatusBadRequest, "用户ID格式错误")
		return
	}

	taskType := c.Param("taskType")
	if !userDB.IsValidTaskType(taskType) {
		response.Fail(c, http.StatusBadRequest, "无效的任务类型")
		return
	}

	if err := h.userTaskConfigRepo.DeleteTaskConfig(c.Request.Context(), userID, taskType); err != nil {
		response.Fail(c, http.StatusInternalServerError, "删除失败")
		return
	}

	response.Success(c, nil)
}
