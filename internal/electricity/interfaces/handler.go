package interfaces

import (
	"context"

	"github.com/domye/campus/internal/electricity/application"
	elecDomain "github.com/domye/campus/internal/electricity/domain"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// ServiceInterface 电费业务接口，便于测试 mock
type ServiceInterface interface {
	GetBalanceByUser(ctx context.Context, userID int) (*application.BalanceResult, *apperror.AppError)
	CreateChargeOrder(ctx context.Context, userID int, amt float64, chargeType string) (*elecDomain.CreateChargeOrderResult, *apperror.AppError)
	GetChargeOrderStatus(ctx context.Context, orderNo string) (*elecDomain.ChargeOrderStatus, *apperror.AppError)
	GetChargeOrderDetail(ctx context.Context, orderNo string) (*elecDomain.ChargeOrderDetail, *apperror.AppError)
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

// CreateChargeOrderRequest 创建充值订单请求
type CreateChargeOrderRequest struct {
	Amount float64 `json:"amount" binding:"required"` // 充值金额（元），0 < amount <= 500
	Type   string  `json:"type"`                      // 充值类型：room（房间，默认）| air（空调）
}

// CreateChargeOrder godoc
// @Summary 创建电费充值订单
// @Description 根据用户绑定的宿舍创建电费充值订单，返回订单号与微信扫码支付链接（Native 支付，有时效）
// @Tags 电费
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body CreateChargeOrderRequest true "充值请求"
// @Success 200 {object} response.Response{data=elecDomain.CreateChargeOrderResult}
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "未登录"
// @Router /electricity/charge/orders [post]
func (h *Handler) CreateChargeOrder(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidUserID, "用户ID格式错误"))
		return
	}

	var req CreateChargeOrderRequest
	if !httputil.BindJSON(c, &req) {
		return
	}
	chargeType := req.Type
	if chargeType == "" {
		chargeType = elecDomain.ChargeTypeRoom
	}

	result, appErr := h.svc.CreateChargeOrder(c.Request.Context(), userID, req.Amount, chargeType)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, result)
}

// GetChargeOrderStatus godoc
// @Summary 查询电费充值订单状态
// @Description 查询充值订单支付状态（W=等待支付，S=支付成功）
// @Tags 电费
// @Security BearerAuth
// @Produce json
// @Param orderNo path string true "平台订单号"
// @Success 200 {object} response.Response{data=elecDomain.ChargeOrderStatus}
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "未登录"
// @Router /electricity/charge/orders/{orderNo} [get]
func (h *Handler) GetChargeOrderStatus(c *gin.Context) {
	orderNo := c.Param("orderNo")
	status, appErr := h.svc.GetChargeOrderStatus(c.Request.Context(), orderNo)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, status)
}

// GetChargeOrderDetail godoc
// @Summary 查询电费充值订单支付明细
// @Description 查询充值订单的支付方式、金额、交易单号等明细
// @Tags 电费
// @Security BearerAuth
// @Produce json
// @Param orderNo path string true "平台订单号"
// @Success 200 {object} response.Response{data=elecDomain.ChargeOrderDetail}
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "未登录"
// @Router /electricity/charge/orders/{orderNo}/detail [get]
func (h *Handler) GetChargeOrderDetail(c *gin.Context) {
	orderNo := c.Param("orderNo")
	detail, appErr := h.svc.GetChargeOrderDetail(c.Request.Context(), orderNo)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, detail)
}
