package router

import (
	"github.com/domye/campus/client"
	"github.com/domye/campus/controller"
	"github.com/gin-gonic/gin"
	"github.com/leehainuo/coco"

	"github.com/domye/campus/middleware"
	"github.com/domye/campus/service"
)

func SetRouter(router *gin.Engine, clientFactory *client.ClientFactory) {
	// API 文档 (Coco)
	docsRouter := coco.New("docs/swagger.json",
		coco.Title("Campus API 文档"),
		coco.Theme("auto"),
		coco.Lang("zh"),
	)
	router.GET("/docs/*any", middleware.PublicRateLimiter.Middleware(), gin.WrapH(docsRouter))

	dormClient := clientFactory.NewDormClient()
	dormService := service.NewDormService(dormClient)
	dormHandler := controller.NewDormHandler(&dormService)
	userHandler := controller.NewUserHandler(&dormService)

	// 业务路由
	SetLaundryRouter(router)
	SetJwxtRouter(router)
	SetUserRouter(router, userHandler)
	SetDormRouter(router, dormHandler)
	SetElectricityRouter(router)
}
