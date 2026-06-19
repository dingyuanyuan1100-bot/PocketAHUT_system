package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetNewsRouter(router *gin.Engine, h *controller.NewsHandler) {
	// 新闻不要求认证（公开数据）
	newsGroup := router.Group("/news")
	newsGroup.Use(middleware.APIRateLimiter.Middleware())
	{
		newsGroup.GET("", h.GetNews)
		newsGroup.GET("/article", h.GetArticle)
	}
}
