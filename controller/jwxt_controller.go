package controller

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/service"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

// GetJwxtGrades godoc
// @Summary 查询成绩
// @Description 查询教务系统成绩
// @Tags 教务系统
// @Security BearerAuth
// @Param semester query string false "开课学期，如 2024-2025-1"
// @Param course query string false "课程性质"
// @Param type query string false "课程名称，支持模糊查询"
// @Success 200 {object} common.Response{data=[]types.JwxtGradeResponse}
// @Router /jwxt/grades [get]
func GetJwxtGrades(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.JwxtGradeQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	html, err := service.GetJwxtGrades(userID, req)
	if err != nil {
		common.Fail(c, 400, "查询失败: "+err.Error())
		return
	}

	common.Success(c, common.ParserJwxtGrades(html))
}

// GetJwxtExamSchedule godoc
// @Summary 查询考试安排
// @Description 查询教务系统考试安排
// @Tags 教务系统
// @Security BearerAuth
// @Param semester query string false "开课学期，如 2024-2025-1"
// @Success 200 {object} common.Response{data=[]types.JwxtExamScheduleResponse}
// @Router /jwxt/exam [get]
func GetJwxtExamSchedule(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.JwxtExamScheduleRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	grade, err := service.GetJwxtExamSchedule(userID, req)
	if err != nil {
		common.Fail(c, 400, "查询失败: "+err.Error())
		return
	}
	common.Success(c, grade)
}

// GetJwxtClassSchedule godoc
// @Summary 查询课程表
// @Description 查询课程表
// @Tags 教务系统
// @Security BearerAuth
// @Param semester query string false "开课学期，如 2024-2025-1"
// @Success 200 {object} common.Response{data=[]types.JwxtClassScheduleResponse}
// @Router /jwxt/course [get]
func GetJwxtClassSchedule(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.JwxtClassScheduleRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	html, err := service.GetJwxtClassSchedule(userID, req)
	if err != nil {
		common.Fail(c, 400, "查询失败: "+err.Error())
		return
	}
	allList, err := common.ParseClassSchedule(html)
	common.Success(c, allList)
}
