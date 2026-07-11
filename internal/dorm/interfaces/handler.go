package interfaces

import (
	"github.com/domye/campus/internal/dorm/application"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
)

// Handler 宿舍领域 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建宿舍领域处理器
func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

// ========== 宿舍绑定（电费查询） ==========

// BindDormRoom godoc
// @Summary 绑定宿舍
// @Description 绑定宿舍信息用于电费查询
// @Tags 宿舍
// @Security BearerAuth
// @Param request body application.DormBindingRequest true "宿舍绑定信息"
// @Success 200 {object} response.Response{data=application.DormBindingResponse}
// @Failure 400 {object} response.Response "参数错误或绑定失败"
// @Router /dorm/bind [post]
func (h *Handler) BindDormRoom(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidUserID, "用户ID格式错误"))
		return
	}

	var req application.DormBindingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	result, appErr := h.svc.BindDormRoom(c.Request.Context(), userID, &req)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}

	response.Success(c, result)
}

// GetDormBinding godoc
// @Summary 获取宿舍绑定
// @Description 获取当前用户绑定的宿舍信息
// @Tags 宿舍
// @Security BearerAuth
// @Success 200 {object} response.Response{data=application.DormBindingVO}
// @Failure 400 {object} response.Response "用户ID错误"
// @Failure 404 {object} response.Response "未找到绑定信息"
// @Router /dorm/binding [get]
func (h *Handler) GetDormBinding(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidUserID, "用户ID格式错误"))
		return
	}

	result, appErr := h.svc.GetDormBinding(c.Request.Context(), userID)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}

	response.Success(c, result)
}

// DeleteDormBinding godoc
// @Summary 删除宿舍绑定
// @Description 删除当前用户的宿舍绑定信息
// @Tags 宿舍
// @Security BearerAuth
// @Success 200 {object} response.Response{data=string}
// @Router /dorm/binding [delete]
func (h *Handler) DeleteDormBinding(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidUserID, "用户ID格式错误"))
		return
	}

	if appErr := h.svc.DeleteDormBindingService(c.Request.Context(), userID); appErr != nil {
		response.FailWithError(c, appErr)
		return
	}

	response.Success(c, "删除成功")
}

// ========== 晚寝签到 ==========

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

	result, appErr := h.svc.GetDormTaskInfo(userID)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}

	response.Success(c, result)
}

// DoDormSign godoc
// @Summary 执行宿舍签到
// @Description 执行宿舍签到，自动获取任务信息并完成签到
// @Tags 宿舍
// @Security BearerAuth
// @Success 200 {object} response.Response{data=string}
// @Failure 401 {object} response.Response "未登录"
// @Router /dorm/sign [post]
func (h *Handler) DoDormSign(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUnauthorized, "未登录"))
		return
	}

	result, appErr := h.svc.DoDormSign(userID)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}

	if result.Success {
		response.Success(c, result.Msg)
	} else {
		response.Fail(c, result.Code, result.Msg)
	}
}
