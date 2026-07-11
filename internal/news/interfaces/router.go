package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册新闻路由
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		// 新闻列表不需要认证（公开数据）
		newsGroup := r.Group("/news")
		newsGroup.Use(middleware.APIRateLimit())
		{
			newsGroup.GET("", h.GetNews)
		}

		// 文章详情需要认证（jwc 内部文章走 VPN 代理，需用户自己的 VPN 会话）
		articleGroup := r.Group("/news")
		articleGroup.Use(middleware.APIRateLimit(), middleware.Auth())
		{
			articleGroup.GET("/article", h.GetArticle)
		}
	}
}
