package controller

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/service"
	"github.com/domye/campus/types"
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
// @Failure 404 {object} common.Response "未绑定"
// @Router /laundry [get]
func (h *LaundryHandler) GetLaundryStatusByUser(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidUserID, "用户ID格式错误"))
		return
	}

	result, appErr := h.service.QueryLaundryByUser(c.Request.Context(), userID)
	if appErr != nil {
		common.FailWithError(c, appErr)
		return
	}

	common.Success(c, result)
}
