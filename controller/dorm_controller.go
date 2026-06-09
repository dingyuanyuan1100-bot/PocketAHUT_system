package controller

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/service"
	"github.com/gin-gonic/gin"
)

// GetDormTaskInfo godoc
// @Summary 获取宿舍任务信息
// @Description 获取宿舍签到任务的详细信息
// @Tags 宿舍
// @Security BearerAuth
// @Success 200 {object} common.Response{data=types.DormTaskInfo}
// @Router /dorm/task [get]
func GetDormTaskInfo(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	result, err := service.GetDormTaskInfo(userID)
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
// @Router /dorm/sign [post]
func DoDormSign(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	result, err := service.DoDormSign(userID)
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
