package router

import "github.com/gin-gonic/gin"

func SetLaundryRouter(router *gin.Engine) {

	laundryRouter := router.Group("/v1")
	{
		laundryRouter.GET("/laundry", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})
	}
}