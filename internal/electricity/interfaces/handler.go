package interfaces

import (
	"github.com/domye/campus/internal/electricity/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// Handler 电费 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建电费处理器
func NewHandler(s *application.Service) *Handler {
	return &Handler{svc: s}
}

// GetDormBuildingList godoc
// @Summary 获取楼栋列表
// @Description 根据校区获取宿舍楼栋列表
// @Tags 电费
// @Param xiaoqu query string true "校区代码：OldS(本部)/NewS(东区)" Enums(OldS, NewS)
// @Success 200 {object} response.Response{data=[]application.BuildingItemResp}
// @Failure 400 {object} response.Response "参数错误"
// @Router /electricity/buildings [get]
func (h *Handler) GetDormBuildingList(c *gin.Context) {
	xiaoqu := c.Query("xiaoqu")
	if xiaoqu == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "缺少校区参数"))
		return
	}
	if xiaoqu != "OldS" && xiaoqu != "NewS" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "校区代码无效，可选值: OldS(本部), NewS(东区)"))
		return
	}

	result, err := h.svc.GetDormBuildingList(xiaoqu)
	if err != nil {
		response.FailWithError(c, err)
		return
	}
	// 转换为前端期望的 camelCase 格式
	items := make([]application.BuildingItemResp, len(result))
	for i, item := range result {
		items[i] = application.BuildingItemResp{
			LdId:   item.LdId,
			LdName: item.LdName,
		}
	}
	response.Success(c, items)
}

// GetBalance godoc
// @Summary 查询电费余额
// @Description 根据用户绑定的宿舍查询电费余额
// @Tags 电费
// @Security BearerAuth
// @Success 200 {object} response.Response{data=application.BalanceResult}
// @Failure 400 {object} response.Response "查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /electricity/balance [get]
func (h *Handler) GetBalance(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidUserID, "用户ID格式错误"))
		return
	}

	result, appErr := h.svc.GetBalanceByUser(c.Request.Context(), userID)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, result)
}
