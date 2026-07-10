package mail

import (
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册邮箱验证码相关路由
func RegisterRoutes(router *gin.Engine, h *Handler) {
	if h == nil {
		return
	}

	// 公开接口：向任意邮箱发送验证码（注册/忘记密码），严格限流
	publicGroup := router.Group("/auth/email-verification-codes")
	publicGroup.Use(middleware.AuthRateLimit())
	{
		publicGroup.POST("", h.SendCodeToEmail)
	}

	// 认证接口：向当前用户已绑定邮箱发送验证码，一般限流
	userGroup := router.Group("/user/email-verification-codes")
	userGroup.Use(middleware.APIRateLimit(), middleware.Auth())
	{
		userGroup.POST("", h.SendCode)
	}
}
