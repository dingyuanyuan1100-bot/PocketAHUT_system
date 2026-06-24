package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetEmailVerifyRouter(router *gin.Engine, h *controller.EmailVerifyHandler) {
	if h == nil {
		return
	}

	publicVerifyGroup := router.Group("/auth/email-verification-codes")
	publicVerifyGroup.Use(middleware.AuthRateLimiter.Middleware())
	{
		publicVerifyGroup.POST("", h.SendCodeToEmail)
	}

	userVerifyGroup := router.Group("/user/email-verification-codes")
	userVerifyGroup.Use(middleware.APIRateLimiter.Middleware(), middleware.Auth())
	{
		userVerifyGroup.POST("", h.SendCode)
	}
}
