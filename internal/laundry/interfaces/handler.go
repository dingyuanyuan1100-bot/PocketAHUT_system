package interfaces

import (
	"context"

	"github.com/domye/campus/internal/laundry/application"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
)

// ServiceInterface 洗衣机业务接口，便于测试 mock
type ServiceInterface interface {
	QueryByUser(ctx context.Context, userID int) (*application.DeviceResult, *apperror.AppError)
}

// Handler 洗衣机 HTTP 处理器
type Handler struct {
	svc ServiceInterface
}

// NewHandler 创建洗衣机处理器
func NewHandler(s ServiceInterface) *Handler {
	return &Handler{svc: s}
}

// GetStatusByUser godoc
// @Summary 查询洗衣机状态
// @Description 根据用户绑定的宿舍查询洗衣机设备状态
// @Tags 洗衣机
// @Security BearerAuth
// @Success 200 {object} response.Response{data=object}
// @Failure 400 {object} response.Response "查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /laundry [get]
func (h *Handler) GetStatusByUser(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidUserID, "用户ID格式错误"))
		return
	}

	result, appErr := h.svc.QueryByUser(c.Request.Context(), userID)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, result)
}
