package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetUserRouter(router *gin.Engine, h *controller.UserHandler) {
	// 一级用户路由组
	userGroup := router.Group("/user")
	{
		// 公开接口（无需认证）— 严格限流
		publicGroup := userGroup.Group("")
		publicGroup.Use(middleware.AuthRateLimiter.Middleware())
		{
			publicGroup.POST("/register", controller.Register)
			publicGroup.POST("/login", controller.Login)
			publicGroup.POST("/token/refresh", controller.RefreshToken)
			publicGroup.POST("/logout", controller.Logout)
			publicGroup.POST("/wechat/login", controller.WeChatLogin)
		}

		// 需要认证的接口 — 一般限流
		authGroup := userGroup.Group("")
		authGroup.Use(middleware.APIRateLimiter.Middleware(), middleware.Auth())
		{
			authGroup.GET("/info", controller.GetUserInfo)
			authGroup.PUT("/profile", controller.UpdateProfile)
			authGroup.PUT("/password", controller.ChangePassword)
			authGroup.POST("/wechat/bind", controller.WeChatBind)
			authGroup.POST("/email/bind", controller.BindEmail)

			// 系统绑定相关
			sysGroup := authGroup.Group("/sys")
			{
				sysGroup.POST("/bind", h.SysBind)
				sysGroup.GET("/list", controller.SysList)
				sysGroup.GET("/status", controller.SysStatus)
				sysGroup.POST("/unbind", controller.SysUnbind)
			}
		}
	}
}
