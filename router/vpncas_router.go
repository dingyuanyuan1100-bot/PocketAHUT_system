package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

// SetVpnCasRouter 设置 VPN 网关路由
// 登录/状态/解绑通过 /user/sys/* 接口处理（见 user_controller.go）
func SetVpnCasRouter(router *gin.Engine, h *controller.VpnCasHandler) {
	vpncasRouter := router.Group("/vpncas")
	vpncasRouter.Use(middleware.APIRateLimiter.Middleware(), middleware.Auth())
	{
		vpncasRouter.POST("/cookie-sync", h.CookieSync)
		vpncasRouter.POST("/build-url", h.BuildURL)
	}
}
