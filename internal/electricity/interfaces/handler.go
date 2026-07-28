package interfaces

import (
	"context"

	"github.com/domye/campus/internal/electricity/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// ServiceInterface 电费业务接口，便于测试 mock
type ServiceInterface interface {
	GetBalanceByUser(ctx context.Context, userID int) (*application.BalanceResult, *apperror.AppError)
}

// Handler 电费 HTTP 处理器
type Handler struct {
	svc ServiceInterface
}

// NewHandler 创建电费处理器
func NewHandler(s ServiceInterface) *Handler {
	return &Handler{svc: s}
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
