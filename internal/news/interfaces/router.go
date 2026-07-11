package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册新闻路由
func RegisterRoutes(router *gin.Engine, h *Handler) {
	// 新闻列表不需要认证（公开数据）
	newsGroup := router.Group("/news")
	newsGroup.Use(middleware.APIRateLimit())
	{
		newsGroup.GET("", h.GetNews)
	}

	// 文章详情需要认证（jwc 内部文章走 VPN 代理，需用户自己的 VPN 会话）
	articleGroup := router.Group("/news")
	articleGroup.Use(middleware.APIRateLimit(), middleware.Auth())
	{
		articleGroup.GET("/article", h.GetArticle)
	}
}
