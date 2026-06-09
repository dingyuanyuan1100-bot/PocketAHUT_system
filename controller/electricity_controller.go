package controller

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/service"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

// ElectricityLogin godoc
// @Summary 电费系统登录
// @Description 使用公共账号登录电费系统
// @Tags 电费
// @Success 200 {object} common.Response
// @Router /electricity/login [post]
func ElectricityLogin(c *gin.Context) {
	result, err := service.ElectricityLogin()
	if err != nil {
		common.Fail(c, 500, "登录失败: "+err.Error())
		return
	}

	if result.Success {
		common.Success(c, gin.H{
			"msg": "登录成功",
		})
	} else {
		common.Fail(c, result.Code, result.Msg)
	}
}

// GetElectricityBalance godoc
// @Summary 查询电费余额
// @Description 查询空调和房间的剩余电量
// @Tags 电费
// @Security BearerAuth
// @Param xiaoqu query string true "校区代码"
// @Param ld_Name query string true "楼栋名称"
// @Param ld_Id query string true "楼栋ID"
// @Param Room_No query string true "房间号（必须3位数字）"
// @Success 200 {object} common.Response
// @Router /electricity/balance [get]
func GetElectricityBalance(c *gin.Context) {
	var req types.ElectricityBalanceRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	result, err := service.GetElectricityBalance(&req)
	if err != nil {
		common.Fail(c, 500, "查询失败: "+err.Error())
		return
	}

	common.Success(c, result)
}