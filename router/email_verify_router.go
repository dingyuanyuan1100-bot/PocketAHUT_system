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
	publicVerifyGroup.Use(middleware.AuthRateLimit())
	{
		publicVerifyGroup.POST("", h.SendCodeToEmail)
	}

	userVerifyGroup := router.Group("/user/email-verification-codes")
	userVerifyGroup.Use(middleware.APIRateLimit(), middleware.Auth())
	{
		userVerifyGroup.POST("", h.SendCode)
	}
}
