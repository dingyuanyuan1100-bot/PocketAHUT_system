package interfaces

import (
	"net/http"

	"github.com/domye/campus/internal/network/application"
	networkDomain "github.com/domye/campus/internal/network/domain"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// Handler 校园网自助服务 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// 显式引用 networkDomain 类型，以便 swag 解析注释中的类型引用（别名 import 需真实使用）
var (
	_ []networkDomain.AccountStatus
	_ []networkDomain.LoginHistoryItem
	_ []networkDomain.OnlineDevice
	_ []networkDomain.BoundDevice
)

// NewHandler 创建处理器
func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

// GetAccountStatus godoc
// @Summary 查询校园网账户状态
// @Description 查询校园网账户的已用时长、流量、余额、套餐等信息（Dr.COM 自助系统）
// @Tags 校园网自助服务
// @Security BearerAuth
// @Success 200 {object} response.Response{data=networkDomain.AccountStatus}
// @Router /network/account [get]
func (h *Handler) GetAccountStatus(c *gin.Context) {
	userID := middleware.GetUserID(c)
	status, err := h.svc.GetAccountStatus(c.Request.Context(), userID)
	if err != nil {
		response.FailUpstream(c, err, "查询失败: "+err.Error())
		return
	}
	response.Success(c, status)
}

// GetLoginHistory godoc
// @Summary 查询上网记录
// @Description 查询校园网近期上网记录（上线/注销时间、IP、MAC、时长、流量）
// @Tags 校园网自助服务
// @Security BearerAuth
// @Success 200 {object} response.Response{data=[]networkDomain.LoginHistoryItem}
// @Router /network/login-history [get]
func (h *Handler) GetLoginHistory(c *gin.Context) {
	userID := middleware.GetUserID(c)
	items, err := h.svc.GetLoginHistory(c.Request.Context(), userID)
	if err != nil {
		response.FailUpstream(c, err, "查询失败: "+err.Error())
		return
	}
	response.Success(c, items)
}

// GetOnlineDevices godoc
// @Summary 查询在线设备
// @Description 查询校园网当前在线设备列表
// @Tags 校园网自助服务
// @Security BearerAuth
// @Success 200 {object} response.Response{data=[]networkDomain.OnlineDevice}
// @Router /network/online [get]
func (h *Handler) GetOnlineDevices(c *gin.Context) {
	userID := middleware.GetUserID(c)
	devices, err := h.svc.GetOnlineDevices(c.Request.Context(), userID)
	if err != nil {
		response.FailUpstream(c, err, "查询失败: "+err.Error())
		return
	}
	response.Success(c, devices)
}

// GetBoundDevices godoc
// @Summary 查询绑定设备
// @Description 查询校园网账号绑定的设备列表（MAC、终端、最近登录信息）
// @Tags 校园网自助服务
// @Security BearerAuth
// @Success 200 {object} response.Response{data=[]networkDomain.BoundDevice}
// @Router /network/devices [get]
func (h *Handler) GetBoundDevices(c *gin.Context) {
	userID := middleware.GetUserID(c)
	devices, err := h.svc.GetBoundDevices(c.Request.Context(), userID)
	if err != nil {
		response.FailUpstream(c, err, "查询失败: "+err.Error())
		return
	}
	response.Success(c, devices)
}

// ForceOffline godoc
// @Summary 强制离线设备
// @Description 强制注销指定会话的在线设备
// @Tags 校园网自助服务
// @Security BearerAuth
// @Param session_id body string true "会话 ID"
// @Success 200 {object} response.Response{data=networkDomain.OfflineResult}
// @Failure 502 {object} response.Response "上游离线操作结果未知，请刷新在线设备状态后再操作"
// @Router /network/offline [post]
func (h *Handler) ForceOffline(c *gin.Context) {
	var req struct {
		SessionID string `json:"session_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, "session_id 不能为空"))
		return
	}
	sessionID := req.SessionID
	userID := middleware.GetUserID(c)
	result, err := h.svc.ForceOffline(c.Request.Context(), userID, sessionID)
	if err != nil {
		response.FailUpstream(c, err, "强制离线失败")
		return
	}
	response.Success(c, result)
}

// Ping 健康检查
func (h *Handler) Ping(c *gin.Context) {
	c.String(http.StatusOK, "pong")
}
