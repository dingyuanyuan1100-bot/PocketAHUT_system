package controller

import (
	"strconv"

	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/service"
	"github.com/gin-gonic/gin"
)

// GetLaundryStatusByUser godoc
// @Summary 查询洗衣机状态
// @Description 根据用户绑定的宿舍楼栋，查询洗衣机设备列表及状态
// @Tags 洗衣机
// @Security BearerAuth
// @Success 200 {object} common.Response{data=types.LaundryDeviceResult}
// @Router /v1/laundry [get]
func GetLaundryStatusByUser(c *gin.Context) {
	userIDStr := middleware.GetUserID(c)
	if userIDStr == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		common.Fail(c, 400, "用户ID格式错误")
		return
	}

	result, err := service.QueryLaundryByUser(userID)
	if err != nil {
		common.Fail(c, 500, "查询失败: "+err.Error())
		return
	}

	common.Success(c, result)
}

// GetLaundryDetail godoc
// @Summary 查询指定 position 的设备列表
// @Description 按海尔洗衣机 positionId 查询所有设备（开发调试用，无需认证）
// @Tags 洗衣机
// @Param positionId query string false "positionId（默认 9284）"
// @Success 200 {object} common.Response{data=types.LaundryDeviceResult}
// @Router /v1/laundry/detail [get]
func GetLaundryDetail(c *gin.Context) {
	positionId := c.Query("positionId")

	result, err := service.GetLaundryDeviceDetail(positionId)
	if err != nil {
		common.Fail(c, 500, "查询失败: "+err.Error())
		return
	}

	common.Success(c, result)
}
