package controller

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/model"
	"github.com/domye/campus/service"
	"github.com/gin-gonic/gin"
)

// GetJwxtGrades godoc
// @Summary 查询成绩
// @Description 查询教务系统成绩（返回原始 HTML）
// @Tags 教务系统
// @Security BearerAuth
// @Param kksj query string false "开课学期，如 2024-2025-1"
// @Param kcxz query string false "课程性质"
// @Param kcmc query string false "课程名称，支持模糊查询"
// @Router /jwxt/grades [get]
func GetJwxtGrades(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req model.JwxtGradeQueryRequest
	if err := c.ShouldBind(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	html, err := service.GetJwxtGrades(userID, req)
	if err != nil {
		common.Fail(c, 400, "查询失败: "+err.Error())
		return
	}

	common.Success(c, html)
}
