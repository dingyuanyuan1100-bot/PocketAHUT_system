package controller

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/service"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

type DormHandler struct {
	service *service.DormService
}

func NewDormHandler(dormService *service.DormService) *DormHandler {
	return &DormHandler{service: dormService}
}

// ========== 宿舍绑定（电费查询） ==========

// BindDormRoom godoc
// @Summary 绑定宿舍
// @Description 绑定宿舍信息用于电费查询
// @Tags 宿舍
// @Security BearerAuth
// @Param request body types.DormBindingRequest true "宿舍绑定信息"
// @Success 200 {object} common.Response{data=types.DormBindingResponse}
// @Failure 400 {object} common.Response "参数错误或绑定失败"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /dorm/bind [post]
func BindDormRoom(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		common.Fail(c, 400, "用户ID格式错误")
		return
	}

	var req types.DormBindingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	result, err := service.BindDormRoom(c.Request.Context(), userID, &req)
	if err != nil {
		common.Fail(c, 500, "绑定失败: "+err.Error())
		return
	}

	common.Success(c, result)
}

// GetDormBinding godoc
// @Summary 获取宿舍绑定
// @Description 获取当前用户绑定的宿舍信息
// @Tags 宿舍
// @Security BearerAuth
// @Success 200 {object} common.Response{data=types.DormBindingResponse}
// @Failure 400 {object} common.Response "用户ID错误"
// @Failure 404 {object} common.Response "未找到绑定信息"
// @Router /dorm/binding [get]
func GetDormBinding(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		common.Fail(c, 400, "用户ID格式错误")
		return
	}

	result, err := service.GetDormBinding(c.Request.Context(), userID)
	if err != nil {
		common.Fail(c, 404, err.Error())
		return
	}

	common.Success(c, result)
}

// DeleteDormBinding godoc
// @Summary 删除宿舍绑定
// @Description 删除当前用户的宿舍绑定信息
// @Tags 宿舍
// @Security BearerAuth
// @Success 200 {object} common.Response{data=string}
// @Failure 400 {object} common.Response "用户ID错误"
// @Failure 500 {object} common.Response "删除失败"
// @Router /dorm/binding [delete]
func DeleteDormBinding(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		common.Fail(c, 400, "用户ID格式错误")
		return
	}

	if err := service.DeleteDormBindingService(c.Request.Context(), userID); err != nil {
		common.Fail(c, 500, "删除失败: "+err.Error())
		return
	}

	common.Success(c, "删除成功")
}

// ========== 晚寝签到 ==========

// GetDormTaskInfo godoc
// @Summary 获取宿舍任务信息
// @Description 获取宿舍签到任务的详细信息
// @Tags 宿舍
// @Security BearerAuth
// @Success 200 {object} common.Response{data=types.DormTaskInfo}
// @Failure 401 {object} common.Response "未登录"
// @Failure 500 {object} common.Response "获取失败"
// @Router /dorm/task [get]
func (h *DormHandler) GetDormTaskInfo(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	result, err := h.service.GetDormTaskInfo(userID)
	if err != nil {
		common.Fail(c, 500, "获取宿舍任务信息失败: "+err.Error())
		return
	}

	common.Success(c, result)
}

// DoDormSign godoc
// @Summary 执行宿舍签到
// @Description 执行宿舍签到，自动获取任务信息并完成签到
// @Tags 宿舍
// @Security BearerAuth
// @Success 200 {object} common.Response{data=string}
// @Failure 401 {object} common.Response "未登录"
// @Failure 500 {object} common.Response "签到失败"
// @Router /dorm/sign [post]
func (h *DormHandler) DoDormSign(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	result, err := h.service.DoDormSign(userID)
	if err != nil {
		common.Fail(c, 500, "签到失败: "+err.Error())
		return
	}

	// 扁平化返回结构：根据外层API的响应决定返回状态
	if result.Success {
		common.Success(c, result.Msg)
	} else {
		common.Fail(c, result.Code, result.Msg)
	}
}
