package controller

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/service"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

// VpnCasHandler VPN 网关处理器
type VpnCasHandler struct {
	service service.VpnCasService
}

// NewVpnCasHandler 创建 VPN 网关处理器
func NewVpnCasHandler(s service.VpnCasService) *VpnCasHandler {
	return &VpnCasHandler{service: s}
}

// CookieSync 同步内部系统 Cookie
// @Summary Cookie 同步
// @Description 同步内部系统的 JSESSIONID（访问内部系统前需调用）
// @Tags VPN 网关
// @Security BearerAuth
// @Param request body types.VpnCasCookieSyncRequest true "Cookie 同步参数"
// @Success 200 {object} common.Response{data=types.VpnCasCookieSyncResponse}
// @Router /vpncas/cookie-sync [post]
func (h *VpnCasHandler) CookieSync(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.VpnCasCookieSyncRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	resp, err := h.service.CookieSync(c.Request.Context(), userID, &req)
	if err != nil {
		common.Fail(c, 400, err.Error())
		return
	}

	common.Success(c, resp)
}

// BuildURL 构建 VPN 代理 URL
// @Summary 构建 VPN 代理 URL
// @Description 根据系统标识和内部路径构建 VPN 代理访问 URL
// @Tags VPN 网关
// @Security BearerAuth
// @Param request body types.VpnCasBuildURLRequest true "URL 构建参数"
// @Success 200 {object} common.Response{data=types.VpnCasBuildURLResponse}
// @Router /vpncas/build-url [post]
func (h *VpnCasHandler) BuildURL(c *gin.Context) {
	var req types.VpnCasBuildURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	resp, err := h.service.BuildURL(&req)
	if err != nil {
		common.Fail(c, 400, err.Error())
		return
	}

	common.Success(c, resp)
}
