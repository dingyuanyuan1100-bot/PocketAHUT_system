package router

import (
	"github.com/gin-gonic/gin"

	"github.com/domye/campus/middleware"
)

func SetFeeRouter(router *gin.Engine) {

	feeRouter := router.Group("/v1")
	feeRouter.Use(middleware.PublicRateLimiter.Middleware())
	{
		feeRouter.GET("/fee", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})
	}
}