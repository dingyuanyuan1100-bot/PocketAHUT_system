package interfaces

import (
	"github.com/domye/campus/internal/wise/application"
	wiseDomain "github.com/domye/campus/internal/wise/domain"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// Handler 88wise HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建 88wise 处理器
func NewHandler(s *application.Service) *Handler {
	return &Handler{svc: s}
}

// identity 返回用户的 app 用户 ID 与请求头携带的 idToken（可为空，交由服务层解析校园账号/登录）。
func (h *Handler) identity(c *gin.Context) (userID, headerToken string) {
	return middleware.GetUserID(c), c.GetHeader("X-Id-Token")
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
	userID, headerToken := h.identity(c)
	result, appErr := h.svc.ScanDevice(c.Request.Context(), userID, headerToken, req.URL)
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
// @Success 200 {object} response.Response{data=application.BalanceVO}
// @Router /wise/balance [get]
func (h *Handler) Balance(c *gin.Context) {
	userID, headerToken := h.identity(c)
	result, appErr := h.svc.GetBalance(c.Request.Context(), userID, headerToken)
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
	userID, headerToken := h.identity(c)
	result, appErr := h.svc.Pay(c.Request.Context(), userID, headerToken, &req)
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
	userID, headerToken := h.identity(c)
	if appErr := h.svc.CtrlOrderPort(c.Request.Context(), userID, headerToken, &wiseDomain.CmdCtrlOrderPortRequest{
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
// @Success 200 {object} response.Response{data=[]application.OrderVO}
// @Router /wise/orders [get]
func (h *Handler) TodayOrders(c *gin.Context) {
	userID, headerToken := h.identity(c)
	result, appErr := h.svc.TodayOrders(c.Request.Context(), userID, headerToken)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, result)
}

// CtrlOrderPortRequest 控制端口请求体
type CtrlOrderPortRequest struct {
	Serial    string `json:"serial" binding:"required"`
	PortIndex int    `json:"portIndex"`
	OrderAct  int    `json:"orderAct" binding:"required"` // 2:开始, 3:暂停, 4:结束
}

// ScanDeviceRequest 扫码请求体
type ScanDeviceRequest struct {
	URL string `json:"url" binding:"required"`
}
