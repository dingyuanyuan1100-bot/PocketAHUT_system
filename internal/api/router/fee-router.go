package router

import "github.com/gin-gonic/gin"

func SetFeeRouter(router *gin.Engine) {

	feeRouter := router.Group("/v1")
	{
		feeRouter.GET("/fee", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})
	}
}