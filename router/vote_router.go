package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetVoteRouter(router *gin.Engine, h *controller.VoteHandler) {
	// 全量走 JWT Auth
	vote := router.Group("/vote")
	vote.Use(middleware.Auth())
	vote.GET("/tasks", h.GetTasks)
	vote.POST("/submit", h.Submit)
	vote.GET("/rankings", h.GetRankings)

	// 管理 API
	admin := router.Group("/admin")
	admin.Use(middleware.AdminAuth())
	admin.POST("/vote/refresh-rankings", h.RefreshRankings)
}
