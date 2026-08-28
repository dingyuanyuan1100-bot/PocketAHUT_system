package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册校园网自助服务路由
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		grp := r.Group("/network")
		grp.Use(middleware.APIRateLimit(), middleware.Auth()) // 需要 JWT 认证
		{
			grp.GET("/account", h.GetAccountStatus)     // 账户状态
			grp.GET("/login-history", h.GetLoginHistory) // 上网记录
			grp.GET("/online", h.GetOnlineDevices)       // 在线设备
			grp.GET("/devices", h.GetBoundDevices)       // 绑定设备
			grp.POST("/offline", h.ForceOffline)          // 强制离线
		}
	}
}
