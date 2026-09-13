package interfaces

import (
	"github.com/domye/campus/internal/dorm/application"
	sharedDomain "github.com/domye/campus/internal/shared/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// Handler 宿舍领域 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建宿舍领域处理器
func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

// GetBuildings godoc
// @Summary 获取楼栋列表
// @Description 根据校区获取宿舍楼栋列表
// @Tags 宿舍
// @Param xiaoqu query string true "校区代码：OldS(本部)/NewS(东区)" Enums(OldS, NewS)
// @Success 200 {object} response.Response{data=[]sharedDomain.BuildingItem}
// @Failure 400 {object} response.Response "参数错误"
// @Router /dorm/buildings [get]
func (h *Handler) GetBuildings(c *gin.Context) {
	xiaoqu := c.Query("xiaoqu")
	if xiaoqu == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "缺少校区参数"))
		return
	}
	items := h.svc.GetBuildings(xiaoqu)
	if items == nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "校区代码无效，可选值: OldS(本部), NewS(东区)"))
		return
	}
	// 显式引用 sharedDomain.BuildingItem 以便 swag 解析注释中的类型引用
	var _ []sharedDomain.BuildingItem = items
	response.Success(c, items)
}
