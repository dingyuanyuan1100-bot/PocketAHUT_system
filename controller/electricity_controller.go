package controller

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/service"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

type ElectricityHandler struct {
	service *service.ElectricityService
}

func NewElectricityHandler(electricityService *service.ElectricityService) *ElectricityHandler {
	return &ElectricityHandler{service: electricityService}
}

// GetDormBuildingList godoc
// @Summary 获取楼栋列表
// @Description 根据校区获取楼栋列表
// @Tags 电费
// @Param xiaoqu query string true "校区代码 (OldS=本部, NewS=东区)"
// @Success 200 {object} common.Response{data=[]types.DormBuildingItem}
// @Failure 400 {object} common.Response "参数错误"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /electricity/buildings [get]
func (h *ElectricityHandler) GetDormBuildingList(c *gin.Context) {
	xiaoqu := c.Query("xiaoqu")
	if xiaoqu == "" {
		common.FailWithError(c, types.NewAppError(types.ErrCodeMissingParam, "缺少校区参数"))
		return
	}

	if xiaoqu != "OldS" && xiaoqu != "NewS" {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "校区代码无效，可选值: OldS(本部), NewS(东区)"))
		return
	}

	result, err := h.service.GetDormBuildingList(xiaoqu)
	if err != nil {
		common.FailWithError(c, err)
		return
	}

	common.Success(c, result)
}

// GetElectricityBalance godoc
// @Summary 查询电费余额
// @Description 根据用户绑定的宿舍查询空调和房间的剩余电量
// @Tags 电费
// @Security BearerAuth
// @Success 200 {object} common.Response{data=types.ElectricityBalanceResult}
// @Failure 400 {object} common.Response "用户ID错误"
// @Failure 500 {object} common.Response "查询失败"
// @Router /electricity/balance [get]
func (h *ElectricityHandler) GetElectricityBalance(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidUserID, "用户ID格式错误"))
		return
	}

	result, appErr := h.service.GetElectricityBalanceByUser(c.Request.Context(), userID)
	if appErr != nil {
		common.FailWithError(c, appErr)
		return
	}

	common.Success(c, result)
}
