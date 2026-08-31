package interfaces

import (
	"context"

	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/wise/application"
	wiseDomain "github.com/domye/campus/internal/wise/domain"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

const casServiceURL = "https://superapp.paas.ahut.edu.cn/pages/tab/index/index"

// Handler 88wise HTTP 处理器
type Handler struct {
	svc          *application.Service
	casLoginer   client.CASLoginer
	credResolver *credential.Resolver
}

// NewHandler 创建 88wise 处理器
func NewHandler(s *application.Service, casLoginer client.CASLoginer, credResolver *credential.Resolver) *Handler {
	return &Handler{svc: s, casLoginer: casLoginer, credResolver: credResolver}
}

// login 通过凭证解析 + CAS 登录获取 idToken（纯逻辑，不写响应）。
func (h *Handler) login(ctx context.Context, userID string) (string, error) {
	vpnUser, vpnPass, err := h.credResolver.ResolveByUserID(ctx, userID, extSysUserCache.VpnCasSysCode, "未绑定智慧校园账号")
	if err != nil {
		return "", err
	}
	return h.casLoginer.LoginByCAS(ctx, vpnUser, vpnPass, casServiceURL)
}

// resolveToken 从请求头或登录凭证获取 idToken（纯函数，不写响应）。
func (h *Handler) resolveToken(c *gin.Context) (string, error) {
	if token := c.GetHeader("X-Id-Token"); token != "" {
		return token, nil
	}
	userID := middleware.GetUserID(c)
	if userID == "" {
		return "", apperror.NewAppError(apperror.ErrCodeMissingParam, "需要提供 X-Id-Token 或登录")
	}
	return h.login(c.Request.Context(), userID)
}

// requireToken 从请求获取 idToken，失败时写响应并返回 false。
func (h *Handler) requireToken(c *gin.Context) (string, bool) {
	token, err := h.resolveToken(c)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "获取token失败", err))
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
	token, ok := h.requireToken(c)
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

// requirePortalURL 从 query 获取 portalURL，为空时写响应并返回 false。
func (h *Handler) requirePortalURL(c *gin.Context) (string, bool) {
	portalURL := c.Query("portalURL")
	if portalURL == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "portalURL 不能为空"))
		return "", false
	}
	return portalURL, true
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
	token, ok := h.requireToken(c)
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
// @Param request body application.PayRequest true "支付请求"
// @Success 200 {object} response.Response
// @Router /wise/pay [post]
func (h *Handler) Pay(c *gin.Context) {
	var req application.PayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "请求参数错误"))
		return
	}
	token, ok := h.requireToken(c)
	if !ok {
		return
	}
	result, appErr := h.svc.Pay(c.Request.Context(), token, &req)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, result)
}

// CtrlOrderPort godoc
// @Summary 控制设备端口
// @Tags 88wise
// @Security BearerAuth
// @Param request body CtrlOrderPortRequest true "控制请求"
// @Success 200 {object} response.Response
// @Router /wise/ctrl [post]
func (h *Handler) CtrlOrderPort(c *gin.Context) {
	var req CtrlOrderPortRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "请求参数错误"))
		return
	}
	token, ok := h.requireToken(c)
	if !ok {
		return
	}
	if appErr := h.svc.CtrlOrderPort(c.Request.Context(), token, req.PortalURL, &wiseDomain.CmdCtrlOrderPortRequest{
		Serial:    req.Serial,
		PortIndex: req.PortIndex,
		OrderAct:  req.OrderAct,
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
	token, ok := h.requireToken(c)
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

// CtrlOrderPortRequest 控制端口请求体
type CtrlOrderPortRequest struct {
	PortalURL  string `json:"portalURL"`
	Serial     string `json:"serial" binding:"required"`
	PortIndex  int    `json:"portIndex"`
	OrderAct   int    `json:"orderAct" binding:"required"` // 2:开始, 3:暂停, 4:结束
}

// ScanDeviceRequest 扫码请求体
type ScanDeviceRequest struct {
	URL string `json:"url" binding:"required"`
}
