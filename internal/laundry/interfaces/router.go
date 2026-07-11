package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册洗衣机路由
func RegisterRoutes(router *gin.Engine, h *Handler) {
	router.GET("/laundry", middleware.APIRateLimit(), middleware.Auth(), h.GetStatusByUser)
}
