package router

import "github.com/gin-gonic/gin"

func SetJwxtRouter(router *gin.Engine) {

	jwxtRouter := router.Group("/v1")
	{
		jwxtRouter.GET("/jwxt", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})
	}
}
