package router

import (
	"github.com/gin-gonic/gin"
	"github.com/leehainuo/coco"

	_ "github.com/domye/campus/docs"
	"github.com/domye/campus/middleware"
)

func SetRouter(router *gin.Engine) {
	// API 文档 (Coco)
	docsRouter := coco.New("docs/swagger.json",
		coco.Title("Campus API 文档"),
		coco.Theme("auto"),
		coco.Lang("zh"),
	)
	router.GET("/docs/*any", middleware.PublicRateLimiter.Middleware(), gin.WrapH(docsRouter))

	// 业务路由
	SetLaundryRouter(router)
	SetJwxtRouter(router)
	SetFeeRouter(router)
	SetUserRouter(router)
	SetDormRouter(router)
	SetElectricityRouter(router)
}
