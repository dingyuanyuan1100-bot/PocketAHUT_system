package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetNewsRouter(router *gin.Engine, h *controller.NewsHandler) {
	// 新闻列表不需要认证（公开数据）
	newsGroup := router.Group("/news")
	newsGroup.Use(middleware.APIRateLimiter.Middleware())
	{
		newsGroup.GET("", h.GetNews)
	}

	// 文章详情需要认证（jwc 内部文章走 VPN 代理，需用户自己的 VPN 会话）
	articleGroup := router.Group("/news")
	articleGroup.Use(middleware.APIRateLimiter.Middleware(), middleware.Auth())
	{
		articleGroup.GET("/article", h.GetArticle)
	}
}
