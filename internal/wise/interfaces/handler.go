package interfaces

import (
	"github.com/domye/campus/internal/wise/application"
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

// ScanDevice godoc
// @Summary 扫码识别设备
// @Description 扫描 88wise 二维码识别设备信息和计费选项
// @Tags 88wise
// @Security BearerAuth
// @Param request body ScanDeviceRequest true "扫码 URL"
// @Success 200 {object} response.Response{data=application.DeviceInfo}
// @Failure 400 {object} response.Response "参数错误"
// @Failure 500 {object} response.Response "识别失败"
// @Router /wise/scan [post]
func (h *Handler) ScanDevice(c *gin.Context) {
	var req ScanDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "请求参数错误"))
		return
	}
	if req.URL == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "url 不能为空"))
		return
	}

	token := c.GetHeader("X-Id-Token")
	if token == "" {
		// 从当前登录用户获取凭证自动登录
		userID := middleware.GetUserID(c)
		if userID == "" {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "需要提供 X-Id-Token 或登录"))
			return
		}
		var err error
		token, err = h.svc.Login(c.Request.Context(), userID)
		if err != nil {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUpstreamError, "登录失败: "+err.Error()))
			return
		}
	}

	result, appErr := h.svc.ScanDevice(c.Request.Context(), token, req.URL)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, result)
}

// GetBalance 查询钱包余额
// @Summary 查询一卡通/支付宝钱包余额
// @Description 根据支付类型查询对应钱包余额
// @Tags 88wise
// @Security BearerAuth
// @Param payType query string true "支付类型: ykt(一卡通), alipay(支付宝)"
// @Success 200 {object} response.Response{data=application.BalanceVO}
// @Failure 400 {object} response.Response "参数错误"
// @Failure 500 {object} response.Response "查询失败"
// @Router /wise/balance [get]
func (h *Handler) Balance(c *gin.Context) {
	payType := c.Query("payType")
	if payType == "" {
		payType = "ykt"
	}

	token := c.GetHeader("X-Id-Token")
	if token == "" {
		userID := middleware.GetUserID(c)
		if userID == "" {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "需要提供 X-Id-Token 或登录"))
			return
		}
		var err error
		token, err = h.svc.Login(c.Request.Context(), userID)
		if err != nil {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUpstreamError, "登录失败: "+err.Error()))
			return
		}
	}

	result, appErr := h.svc.GetBalance(c.Request.Context(), token, payType)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, result)
}

// Pay godoc
// @Summary 发起一卡通支付
// @Description 选择计费选项后发起一卡通支付
// @Tags 88wise
// @Security BearerAuth
// @Param request body PayRequest true "支付请求"
// @Success 200 {object} response.Response "支付成功"
// @Failure 400 {object} response.Response "余额不足等"
// @Failure 500 {object} response.Response "支付失败"
// @Router /wise/pay [post]
func (h *Handler) Pay(c *gin.Context) {
	var req PayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "请求参数错误"))
		return
	}
	if req.PosID == 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "posID 不能为空"))
		return
	}

	token := c.GetHeader("X-Id-Token")
	if token == "" {
		userID := middleware.GetUserID(c)
		if userID == "" {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "需要提供 X-Id-Token 或登录"))
			return
		}
		var err error
		token, err = h.svc.Login(c.Request.Context(), userID)
		if err != nil {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUpstreamError, "登录失败: "+err.Error()))
			return
		}
	}

	if appErr := h.svc.Pay(c.Request.Context(), token, &application.PayRequest{PosID: req.PosID, OptionIndex: req.OptionIndex}); appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, nil)
}

// TodayOrders godoc
// @Summary 查询当日订单
// @Description 查询当前用户当日订单列表
// @Tags 88wise
// @Security BearerAuth
// @Success 200 {object} response.Response{data=[]application.OrderVO}
// @Failure 500 {object} response.Response "查询失败"
// @Router /wise/orders [get]
func (h *Handler) TodayOrders(c *gin.Context) {
	token := c.GetHeader("X-Id-Token")
	if token == "" {
		userID := middleware.GetUserID(c)
		if userID == "" {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "需要提供 X-Id-Token 或登录"))
			return
		}
		var err error
		token, err = h.svc.Login(c.Request.Context(), userID)
		if err != nil {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUpstreamError, "登录失败: "+err.Error()))
			return
		}
	}
	result, appErr := h.svc.TodayOrders(c.Request.Context(), token)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, result)
}

// ScanDeviceRequest 扫码请求体
type ScanDeviceRequest struct {
	URL      string `json:"url" binding:"required"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// PayRequest 支付请求体
type PayRequest struct {
	PosID       int    `json:"posID" binding:"required"`
	OptionIndex int    `json:"optionIndex"`  // 计费选项索引
	PayType     string `json:"payType"`      // ykt:一卡通, alipay:支付宝, 默认一卡通
}
