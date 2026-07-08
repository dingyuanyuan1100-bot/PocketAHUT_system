package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetLibraryRouter(router *gin.Engine, h *controller.LibraryHandler) {
	libraryGroup := router.Group("/library")
	libraryGroup.Use(middleware.APIRateLimit())
	{
		libraryGroup.GET("/search", h.SearchBooks)
		libraryGroup.GET("/detail", h.GetBookDetail)
	}
}
