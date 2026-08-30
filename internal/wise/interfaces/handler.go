package interfaces

import (
	"context"

	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/wise/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

const casServiceURL = "https://superapp.paas.ahut.edu.cn/pages/tab/index/index"

// Handler 88wise HTTP 处理器
type Handler struct {
	svc          *application.Service
	casLoginer   application.CASLoginer
	credResolver *credential.Resolver
}

// NewHandler 创建 88wise 处理器
func NewHandler(s *application.Service, casLoginer application.CASLoginer, credResolver *credential.Resolver) *Handler {
	return &Handler{svc: s, casLoginer: casLoginer, credResolver: credResolver}
}

// login 通过凭证解析 + CAS 登录获取 idToken（纯逻辑，不写响应）。
func (h *Handler) login(ctx context.Context, userID string) (string, error) {
	vpnUser, vpnPass, err := h.credResolver.ResolveByUserID(ctx, userID, "vpncas", "未绑定智慧校园账号")
	if err != nil {
		return "", err
	}
	return h.casLoginer.LoginByCAS(ctx, vpnUser, vpnPass, casServiceURL)
}

// resolveToken 从请求头或登录凭证获取 idToken。
func (h *Handler) resolveToken(c *gin.Context) (string, bool) {
	token := c.GetHeader("X-Id-Token")
	if token != "" {
		return token, true
	}
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "需要提供 X-Id-Token 或登录"))
		return "", false
	}
	token, err := h.login(c.Request.Context(), userID)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUpstreamError, "登录失败: "+err.Error()))
		return "", false
	}
	return token, true
}

// ScanDevice godoc
// @Summary 扫码识别设备
// @Tags 88wise
// @Security BearerAuth
// @Param request body ScanDeviceRequest true "扫码 URL"
// @Success 200 {object} response.Response{data=application.DeviceInfo}
// @Router /wise/scan [post]
func (h *Handler) ScanDevice(c *gin.Context) {
	var req ScanDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "请求参数错误"))
		return
	}
	token, ok := h.resolveToken(c)
	if !ok {
		return
	}
	result, appErr := h.svc.ScanDevice(c.Request.Context(), token, req.URL)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, result)
}

// Balance godoc
// @Summary 查询钱包余额
// @Tags 88wise
// @Security BearerAuth
// @Param portalURL query string true "设备 portal URL"
// @Param payType query string false "支付类型" default(ykt)
// @Success 200 {object} response.Response{data=application.BalanceVO}
// @Router /wise/balance [get]
func (h *Handler) Balance(c *gin.Context) {
	portalURL := c.Query("portalURL")
	if portalURL == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "portalURL 不能为空"))
		return
	}
	token, ok := h.resolveToken(c)
	if !ok {
		return
	}
	payType := c.DefaultQuery("payType", "ykt")
	result, appErr := h.svc.GetBalance(c.Request.Context(), token, portalURL, payType)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, result)
}

// Pay godoc
// @Summary 发起支付
// @Tags 88wise
// @Security BearerAuth
// @Param request body PayRequest true "支付请求"
// @Success 200 {object} response.Response
// @Router /wise/pay [post]
func (h *Handler) Pay(c *gin.Context) {
	var req PayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "请求参数错误"))
		return
	}
	if req.PortalURL == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "portalURL 不能为空"))
		return
	}
	token, ok := h.resolveToken(c)
	if !ok {
		return
	}
	if appErr := h.svc.Pay(c.Request.Context(), token, req.PortalURL, &application.PayRequest{
		PosID:       req.PosID,
		OptionIndex: req.OptionIndex,
		PayType:     req.PayType,
	}); appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, nil)
}

// TodayOrders godoc
// @Summary 查询当日订单
// @Tags 88wise
// @Security BearerAuth
// @Param portalURL query string true "设备 portal URL"
// @Success 200 {object} response.Response{data=[]application.OrderVO}
// @Router /wise/orders [get]
func (h *Handler) TodayOrders(c *gin.Context) {
	portalURL := c.Query("portalURL")
	if portalURL == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "portalURL 不能为空"))
		return
	}
	token, ok := h.resolveToken(c)
	if !ok {
		return
	}
	result, appErr := h.svc.TodayOrders(c.Request.Context(), token, portalURL)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, result)
}

// ScanDeviceRequest 扫码请求体
type ScanDeviceRequest struct {
	URL string `json:"url" binding:"required"`
}

// PayRequest 支付请求体
type PayRequest struct {
	PortalURL   string `json:"portalURL" binding:"required"`
	PosID       int    `json:"posID" binding:"required"`
	OptionIndex int    `json:"optionIndex"`
	PayType     string `json:"payType"` // ykt:一卡通, alipay:支付宝
}
