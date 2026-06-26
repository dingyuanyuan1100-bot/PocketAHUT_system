package controller

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/service"
	"github.com/gin-gonic/gin"
)

type LaundryHandler struct {
	service *service.LaundryService
}

func NewLaundryHandler(laundryService *service.LaundryService) *LaundryHandler {
	return &LaundryHandler{service: laundryService}
}

// GetLaundryStatusByUser godoc
// @Summary 查询洗衣机状态
// @Description 根据用户绑定的宿舍楼栋，查询洗衣机设备列表及状态
// @Tags 洗衣机
// @Security BearerAuth
// @Success 200 {object} common.Response{data=types.LaundryDeviceResult}
// @Failure 400 {object} common.Response "用户ID错误"
// @Failure 500 {object} common.Response "查询失败"
// @Router /laundry [get]
func (h *LaundryHandler) GetLaundryStatusByUser(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		common.Fail(c, 400, "用户ID格式错误")
		return
	}

	result, err := h.service.QueryLaundryByUser(c.Request.Context(), userID)
	if err != nil {
		common.Fail(c, 500, "查询失败: "+err.Error())
		return
	}

	common.Success(c, result)
}
