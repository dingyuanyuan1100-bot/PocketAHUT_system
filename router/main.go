package router

import (
	"embed"

	"github.com/domye/campus/client"
	"github.com/domye/campus/controller"
	"github.com/domye/campus/service"
	"github.com/gin-gonic/gin"
	"github.com/leehainuo/coco"
)

func SetRouter(router *gin.Engine, clientFactory *client.ClientFactory, adminFS embed.FS, adminIndexPage []byte) {
	// API 文档 (Coco)
	docsRouter := coco.New("docs/swagger.json",
		coco.Title("Campus API 文档"),
		coco.Theme("auto"),
		coco.Lang("zh"),
	)
	router.GET("/docs/*any", gin.WrapH(docsRouter))

	dormClient := clientFactory.NewDormClient()
	dormService := service.NewDormService(dormClient)
	dormHandler := controller.NewDormHandler(&dormService)

	laundryClient := clientFactory.NewLaundryClient()
	laundryService := service.NewLaundryService(laundryClient)
	laundryHandler := controller.NewLaundryHandler(&laundryService)

	electricityClient := clientFactory.NewElectricityClient()
	electricityService := service.NewElectricityService(electricityClient)
	electricityHandler := controller.NewElectricityHandler(&electricityService)

	classroomClient := clientFactory.NewClassroomClient()
	classroomService := service.NewClassroomService(classroomClient)
	classroomHandler := controller.NewClassroomHandler(&classroomService)

	jwxtClient := clientFactory.NewJwxtClient()
	jwxtService := service.NewJwxtService(&jwxtClient)
	jwxtHandler := controller.NewJwxtHandler(&jwxtService)

	newsService := service.NewNewsService()
	newsHandler := controller.NewNewsHandler(newsService)

	statsService := service.NewStatsService()
	statsHandler := controller.NewStatsHandler(statsService)

	cafeteriaService := service.NewCafeteriaService()
	cafeteriaHandler := controller.NewCafeteriaHandler(cafeteriaService)

	voteService := service.NewVoteService()
	voteHandler := controller.NewVoteHandler(voteService)

	notificationService := service.NewNotificationService()
	notificationHandler := controller.NewNotificationHandler(notificationService)

	userHandler := controller.NewUserHandler(&dormService, &jwxtService)

	// 业务路由
	SetStatsRouter(router, statsHandler)
	SetNewsRouter(router, newsHandler)
	SetClassroomRouter(router, classroomHandler)
	SetLaundryRouter(router, laundryHandler)
	SetJwxtRouter(router, jwxtHandler)
	SetUserRouter(router, userHandler)
	SetDormRouter(router, dormHandler)
	SetElectricityRouter(router, electricityHandler)
	SetCafeteriaRouter(router, cafeteriaHandler)
	SetVoteRouter(router, voteHandler)
	SetNotificationRouter(router, notificationHandler)

	// 管理后台前端（SPA，嵌在 Go 二进制中）
	SetAdminWebRouter(router, adminFS, adminIndexPage)
}
