package interfaces

import (
	"net/http"
	"strconv"

	"github.com/domye/campus/internal/scheduler/application"
	"github.com/domye/campus/internal/shared"
	"github.com/domye/campus/middleware"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/response"
)

// globalScheduler 供测试接口手动触发任务时引用
var globalScheduler *application.Scheduler

// SetGlobalScheduler 设置全局调度器引用（由 main.go 注入）
func SetGlobalScheduler(s *application.Scheduler) {
	globalScheduler = s
}

// Handler 定时任务 HTTP 处理器
type Handler struct {
	svc              *application.Scheduler
	userRepo          *userDB.UserRepo
	userTaskConfigRepo *userDB.UserTaskConfigRepo
}

// NewHandler 创建定时任务处理器
func NewHandler(s *application.Scheduler, userRepo *userDB.UserRepo, userTaskConfigRepo *userDB.UserTaskConfigRepo) *Handler {
	return &Handler{svc: s, userRepo: userRepo, userTaskConfigRepo: userTaskConfigRepo}
}

// ListTasks 获取当前用户所有任务配置
// @Summary 获取当前用户所有任务配置
// @Tags 定时任务
// @Security BearerAuth
// @Success 200 {object} response.Response{data=map[string]interface{}}
// @Router /user/tasks [get]
func (h *Handler) ListTasks(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "用户ID格式错误")
		return
	}

	configs, err := h.userTaskConfigRepo.GetTaskConfigsByUserID(c.Request.Context(), userID)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "查询失败")
		return
	}

	if configs == nil {
		configs = []userDB.UserTaskConfig{}
	}

	response.Success(c, gin.H{"tasks": configs})
}

// UpsertElectricityTask 创建或更新电费提醒任务配置
// @Summary 创建或更新电费提醒任务配置
// @Tags 定时任务
// @Security BearerAuth
// @Param body body application.UpsertElectricityRequest true "请求参数"
// @Success 200 {object} response.Response
// @Router /user/tasks/electricity [put]
func (h *Handler) UpsertElectricityTask(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "用户ID格式错误")
		return
	}

	var req application.UpsertElectricityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}

	if !userDB.IsValidWindow(req.Window) {
		response.Fail(c, http.StatusBadRequest, "无效的时间窗口，可选: 08:00~12:00, 12:00~16:00, 16:00~20:00, 20:00~24:00")
		return
	}

	// 检查邮箱
	user, err := h.userRepo.GetUserByID(c.Request.Context(), strconv.Itoa(userID))
	if err != nil || user.Email == nil || *user.Email == "" {
		response.Fail(c, http.StatusBadRequest, "请先绑定邮箱")
		return
	}

	cfg := &userDB.UserTaskConfig{
		UserID:   userID,
		TaskType: "electricity",
		Enabled:  req.Enabled,
		Window:   req.Window,
		PushTime: userDB.RandomPushTimeInWindow(req.Window),
	}

	// 如果已有配置，保留 ID 实现更新
	existing, err := h.userTaskConfigRepo.GetTaskConfig(c.Request.Context(), userID, "electricity")
	if err == nil && existing != nil {
		cfg.ID = existing.ID
	}

	if err := h.userTaskConfigRepo.UpsertTaskConfig(c.Request.Context(), cfg); err != nil {
		response.Fail(c, http.StatusInternalServerError, "保存失败")
		return
	}

	response.Success(c, cfg)
}

// UpsertGradeTask 创建或更新成绩提醒任务配置
// @Summary 创建或更新成绩提醒任务配置
// @Tags 定时任务
// @Security BearerAuth
// @Param body body application.UpsertGradeRequest true "请求参数"
// @Success 200 {object} response.Response
// @Router /user/tasks/grade [put]
func (h *Handler) UpsertGradeTask(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "用户ID格式错误")
		return
	}

	var req application.UpsertGradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}

	// 检查邮箱
	user, err := h.userRepo.GetUserByID(c.Request.Context(), strconv.Itoa(userID))
	if err != nil || user.Email == nil || *user.Email == "" {
		response.Fail(c, http.StatusBadRequest, "请先绑定邮箱")
		return
	}

	cfg := &userDB.UserTaskConfig{
		UserID:   userID,
		TaskType: "grade",
		Enabled:  req.Enabled,
	}

	// 如果已有配置，保留原有间隔，只更新 enabled
	existing, err := h.userTaskConfigRepo.GetTaskConfig(c.Request.Context(), userID, "grade")
	if err == nil && existing != nil {
		cfg.ID = existing.ID
		cfg.CheckOffset = existing.CheckOffset
	} else {
		// 首次启用，随机分配 3~5 小时检查间隔
		cfg.CheckOffset = userDB.DefaultGradeInterval()
	}

	if err := h.userTaskConfigRepo.UpsertTaskConfig(c.Request.Context(), cfg); err != nil {
		response.Fail(c, http.StatusInternalServerError, "保存失败")
		return
	}

	response.Success(c, cfg)
}

// TestExecuteTask [测试] 手动触发指定用户的定时任务
// @Summary [测试] 手动触发指定用户的定时任务
// @Tags 定时任务
// @Security AdminAuth
// @Param taskType path string true "任务类型: electricity/grade"
// @Param userId path int true "用户ID"
// @Param force query bool false "成绩测试：true=强制发送邮件（跳过hash比较）"
// @Success 200 {object} response.Response
// @Router /admin/tasks/test/{taskType}/{userId} [post]
func (h *Handler) TestExecuteTask(c *gin.Context) {
	taskType := c.Param("taskType")
	userID := shared.GetPathInt(c, "userId")
	if userID <= 0 {
		response.Fail(c, http.StatusBadRequest, "无效的用户ID")
		return
	}
	if taskType != "electricity" && taskType != "grade" {
		response.Fail(c, http.StatusBadRequest, "无效的任务类型")
		return
	}

	if globalScheduler == nil {
		response.Fail(c, http.StatusInternalServerError, "调度器未初始化")
		return
	}

	ctx := c.Request.Context()
	var err error
	switch taskType {
	case "electricity":
		err = globalScheduler.TestExecuteElectricity(ctx, userID)
	case "grade":
		force := c.DefaultQuery("force", "false") == "true"
		err = globalScheduler.TestExecuteGrade(ctx, userID, force)
	}

	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "任务已触发", "user_id": userID, "task_type": taskType})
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
	if taskType != "electricity" && taskType != "grade" {
		response.Fail(c, http.StatusBadRequest, "无效的任务类型")
		return
	}

	if err := h.userTaskConfigRepo.DeleteTaskConfig(c.Request.Context(), userID, taskType); err != nil {
		response.Fail(c, http.StatusInternalServerError, "删除失败")
		return
	}

	response.Success(c, nil)
}
