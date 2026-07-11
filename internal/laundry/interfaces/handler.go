package interfaces

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/internal/laundry/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

// Handler 洗衣机 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建洗衣机处理器
func NewHandler(s *application.Service) *Handler {
	return &Handler{svc: s}
}

// GetStatusByUser 根据用户绑定的宿舍查询洗衣机状态
func (h *Handler) GetStatusByUser(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidUserID, "用户ID格式错误"))
		return
	}

	result, appErr := h.svc.QueryByUser(c.Request.Context(), userID)
	if appErr != nil {
		common.FailWithError(c, appErr)
		return
	}
	common.Success(c, result)
}
