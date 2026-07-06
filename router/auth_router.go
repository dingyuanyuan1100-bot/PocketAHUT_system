package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetAuthRouter(router *gin.Engine, h *controller.AuthHandler) {
	if h == nil {
		return
	}

	// 忘记密码 — 严格限流
	forgotGroup := router.Group("/auth/password/reset")
	forgotGroup.Use(middleware.AuthRateLimiter.Middleware())
	{
		forgotGroup.POST("/send-code", h.ForgotPasswordSendCode)
		forgotGroup.POST("", h.ForgotPasswordReset)
	}
}
