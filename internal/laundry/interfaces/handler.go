package interfaces

import (
	"github.com/domye/campus/internal/laundry/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// Handler 洗衣机 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建洗衣机处理器
func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

// GetStatusByUser godoc
// @Summary 查询洗衣机状态
// @Description 根据用户绑定的宿舍查询洗衣机设备状态；floor 缺省为绑定宿舍楼层，可指定其它楼层
// @Tags 洗衣机
// @Security BearerAuth
// @Param floor query string false "楼层号（1-6），缺省为绑定宿舍楼层"
// @Success 200 {object} response.Response{data=object}
// @Failure 400 {object} response.Response "查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /laundry [get]
func (h *Handler) GetStatusByUser(c *gin.Context) {
	userID, ok := middleware.MustGetUserIDInt(c)
	if !ok {
		return
	}

	result, appErr := h.svc.QueryByUser(c.Request.Context(), userID, c.Query("floor"))
	if appErr != nil {
		// 部分数据源失败时 result 非空，连同已得数据一起返回；否则退化为普通错误响应。
		if result != nil {
			response.FailWithErrorData(c, appErr, result)
			return
		}
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, result)
}
