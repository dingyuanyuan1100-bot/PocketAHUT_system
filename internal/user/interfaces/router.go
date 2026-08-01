package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册用户相关路由（合并原 user_router.go / auth_router.go / email_verify_router.go）。
func RegisterRoutes(h *Handler, sysBindH *SysBindHandler) router.Registrant {
	return func(r gin.IRouter) {
		// ========================
		// /user/* 路由 — 用户管理
		// ========================
		userGroup := r.Group("/user")
		{
			// 公开接口（无需认证）— 严格限流
			publicGroup := userGroup.Group("")
			publicGroup.Use(middleware.AuthRateLimit())
			{
				publicGroup.POST("/register", h.Register)
				publicGroup.POST("/login", h.Login)
				publicGroup.POST("/token/refresh", h.RefreshToken)
				publicGroup.POST("/logout", h.Logout)
				publicGroup.POST("/wechat/login", h.WeChatLogin)
				publicGroup.POST("/email/login", h.EmailLogin)
			}

			// 需要认证的接口 — 一般限流
			authGroup := userGroup.Group("")
			authGroup.Use(middleware.APIRateLimit(), middleware.Auth())
			{
				authGroup.GET("/info", h.GetUserInfo)
				authGroup.PUT("/profile", h.UpdateProfile)
				authGroup.PUT("/password", h.ChangePassword)
				authGroup.POST("/wechat/bind", h.WeChatBind)
				authGroup.POST("/email/bind", h.BindEmail)

				// 系统绑定相关
				sysGroup := authGroup.Group("/sys")
				{
					sysGroup.POST("/bind", sysBindH.SysBind)
					sysGroup.GET("/list", sysBindH.SysList)
					sysGroup.GET("/status", sysBindH.SysStatus)
					sysGroup.POST("/unbind", sysBindH.SysUnbind)
					sysGroup.PUT("/vpn", sysBindH.SysVpnToggle)
				}
			}
		}

		// ========================
		// /auth/password/reset/* 路由 — 忘记密码
		// ========================
		forgotGroup := r.Group("/auth/password/reset")
		forgotGroup.Use(middleware.AuthRateLimit())
		{
			forgotGroup.POST("/send-code", h.ForgotPasswordSendCode)
			forgotGroup.POST("", h.ForgotPasswordReset)
		}

		// ========================
		// 邮箱验证码路由
		// ========================
		// 公开：向任意邮箱发送验证码（注册/忘记密码），严格限流
		publicVerifyGroup := r.Group("/auth/email-verification-codes")
		publicVerifyGroup.Use(middleware.AuthRateLimit())
		{
			publicVerifyGroup.POST("", h.SendCodeToEmail)
		}

		// 认证：向当前用户已绑定邮箱发送验证码，一般限流
		userVerifyGroup := r.Group("/user/email-verification-codes")
		userVerifyGroup.Use(middleware.APIRateLimit(), middleware.Auth())
		{
			userVerifyGroup.POST("", h.SendCode)
		}
	}
}
