package controller

import (
	"net/http"
	"strconv"

	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/service"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/gin-gonic/gin"
)

// globalScheduler 供测试接口手动触发任务时引用
var globalScheduler *service.Scheduler

// SetGlobalScheduler 设置全局调度器引用（由 main.go 注入）
func SetGlobalScheduler(s *service.Scheduler) {
	globalScheduler = s
}

type TaskHandler struct{}

func NewTaskHandler() *TaskHandler {
	return &TaskHandler{}
}

// ListTasks godoc
// @Summary 获取当前用户所有任务配置
// @Tags 定时任务
// @Security BearerAuth
// @Success 200 {object} common.Response{data=map[string]interface{}}
// @Router /user/tasks [get]
func (h *TaskHandler) ListTasks(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		common.Fail(c, http.StatusBadRequest, "用户ID格式错误")
		return
	}

	configs, err := userDB.GetTaskConfigsByUserID(c.Request.Context(), userID)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "查询失败")
		return
	}

	if configs == nil {
		configs = []userDB.UserTaskConfig{}
	}

	common.Success(c, gin.H{"tasks": configs})
}

type upsertElectricityRequest struct {
	Enabled bool   `json:"enabled"`
	Window  string `json:"window"`
}

// UpsertElectricityTask godoc
// @Summary 创建或更新电费提醒任务配置
// @Tags 定时任务
// @Security BearerAuth
// @Param body body upsertElectricityRequest true "请求参数"
// @Success 200 {object} common.Response
// @Router /user/tasks/electricity [put]
func (h *TaskHandler) UpsertElectricityTask(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		common.Fail(c, http.StatusBadRequest, "用户ID格式错误")
		return
	}

	var req upsertElectricityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}

	if !userDB.IsValidWindow(req.Window) {
		common.Fail(c, http.StatusBadRequest, "无效的时间窗口，可选: 08:00~12:00, 12:00~16:00, 16:00~20:00, 20:00~24:00")
		return
	}

	// 检查邮箱
	user, err := userDB.GetUserByID(c.Request.Context(), strconv.Itoa(userID))
	if err != nil || user.Email == nil || *user.Email == "" {
		common.Fail(c, http.StatusBadRequest, "请先绑定邮箱")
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
	existing, err := userDB.GetTaskConfig(c.Request.Context(), userID, "electricity")
	if err == nil && existing != nil {
		cfg.ID = existing.ID
	}

	if err := userDB.UpsertTaskConfig(c.Request.Context(), cfg); err != nil {
		common.Fail(c, http.StatusInternalServerError, "保存失败")
		return
	}

	common.Success(c, cfg)
}

type upsertGradeRequest struct {
	Enabled bool `json:"enabled"`
}

// UpsertGradeTask godoc
// @Summary 创建或更新成绩提醒任务配置
// @Tags 定时任务
// @Security BearerAuth
// @Param body body upsertGradeRequest true "请求参数"
// @Success 200 {object} common.Response
// @Router /user/tasks/grade [put]
func (h *TaskHandler) UpsertGradeTask(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		common.Fail(c, http.StatusBadRequest, "用户ID格式错误")
		return
	}

	var req upsertGradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}

	// 检查邮箱
	user, err := userDB.GetUserByID(c.Request.Context(), strconv.Itoa(userID))
	if err != nil || user.Email == nil || *user.Email == "" {
		common.Fail(c, http.StatusBadRequest, "请先绑定邮箱")
		return
	}

	cfg := &userDB.UserTaskConfig{
		UserID:   userID,
		TaskType: "grade",
		Enabled:  req.Enabled,
	}

	// 如果已有配置，保留原有间隔，只更新 enabled
	existing, err := userDB.GetTaskConfig(c.Request.Context(), userID, "grade")
	if err == nil && existing != nil {
		cfg.ID = existing.ID
		cfg.CheckOffset = existing.CheckOffset
	} else {
		// 首次启用，随机分配 3~5 小时检查间隔
		cfg.CheckOffset = userDB.DefaultGradeInterval()
	}

	if err := userDB.UpsertTaskConfig(c.Request.Context(), cfg); err != nil {
		common.Fail(c, http.StatusInternalServerError, "保存失败")
		return
	}

	common.Success(c, cfg)
}

// TestExecuteTask godoc
// @Summary [测试] 手动触发指定用户的定时任务
// @Tags 定时任务
// @Security AdminAuth
// @Param taskType path string true "任务类型: electricity/grade"
// @Param userId path int true "用户ID"
// @Param force query bool false "成绩测试：true=强制发送邮件（跳过hash比较）"
// @Success 200 {object} common.Response
// @Router /admin/tasks/test/{taskType}/{userId} [post]
func (h *TaskHandler) TestExecuteTask(c *gin.Context) {
	taskType := c.Param("taskType")
	userID := getPathInt(c, "userId")
	if userID <= 0 {
		common.Fail(c, http.StatusBadRequest, "无效的用户ID")
		return
	}
	if taskType != "electricity" && taskType != "grade" {
		common.Fail(c, http.StatusBadRequest, "无效的任务类型")
		return
	}

	if globalScheduler == nil {
		common.Fail(c, http.StatusInternalServerError, "调度器未初始化")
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
		common.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	common.Success(c, gin.H{"message": "任务已触发", "user_id": userID, "task_type": taskType})
}

// DeleteTask godoc
// @Summary 删除指定类型的任务配置
// @Tags 定时任务
// @Security BearerAuth
// @Param taskType path string true "任务类型: electricity/grade"
// @Success 200 {object} common.Response
// @Router /user/tasks/{taskType} [delete]
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		common.Fail(c, http.StatusBadRequest, "用户ID格式错误")
		return
	}

	taskType := c.Param("taskType")
	if taskType != "electricity" && taskType != "grade" {
		common.Fail(c, http.StatusBadRequest, "无效的任务类型")
		return
	}

	if err := userDB.DeleteTaskConfig(c.Request.Context(), userID, taskType); err != nil {
		common.Fail(c, http.StatusInternalServerError, "删除失败")
		return
	}

	common.Success(c, nil)
}
