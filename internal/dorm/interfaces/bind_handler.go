package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	dormApp "github.com/domye/campus/internal/dorm/application"
	"github.com/gin-gonic/gin"
)

// ---------- 宿舍绑定（电费查询） ----------

// BindDormRoom godoc
// @Summary 绑定宿舍
// @Description 绑定宿舍信息用于电费查询
// @Tags 宿舍
// @Security BearerAuth
// @Param request body dormApp.DormBindingRequest true "宿舍绑定信息"
// @Success 200 {object} response.Response{data=dormApp.DormBindingResponse}
// @Failure 400 {object} response.Response "参数错误或绑定失败"
// @Router /dorm/bind [post]
func (h *Handler) BindDormRoom(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidUserID, "用户ID格式错误"))
		return
	}

	var req dormApp.DormBindingRequest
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
// @Success 200 {object} response.Response{data=dormApp.DormBindingVO}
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
