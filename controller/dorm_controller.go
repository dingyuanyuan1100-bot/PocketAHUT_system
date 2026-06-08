package controller

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/model"
	"github.com/domye/campus/service"
	"github.com/gin-gonic/gin"
)

// GetDormTaskInfo godoc
// @Summary 获取宿舍任务信息
// @Description 获取宿舍签到任务的详细信息
// @Tags 宿舍
// @Security BearerAuth
// @Param signDate query string true "签到日期 (YYYY-MM-DD)"
// @Router /dorm/task [get]
func GetDormTaskInfo(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req model.DormTaskRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	result, err := service.GetDormTaskInfo(userID, req.SignDate)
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
// @Param request body model.DormSignRequest true "签到参数"
// @Router /dorm/sign [post]
func DoDormSign(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req model.DormSignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	result, err := service.DoDormSign(userID, req.SignDate)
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
