package router

import (
	"github.com/domye/campus/client"
	"github.com/domye/campus/controller"
	"github.com/gin-gonic/gin"
	"github.com/leehainuo/coco"

	"github.com/domye/campus/service"
)

func SetRouter(router *gin.Engine, clientFactory *client.ClientFactory) {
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

	vpncasClient := clientFactory.NewVpnCasClient()
	vpncasService := service.NewVpnCasService(vpncasClient)
	vpncasHandler := controller.NewVpnCasHandler(vpncasService)

	classroomClient := clientFactory.NewClassroomClient()
	classroomService := service.NewClassroomService(classroomClient)
	classroomHandler := controller.NewClassroomHandler(&classroomService)

	jwxtClient := clientFactory.NewJwxtClient()
	jwxtService := service.NewJwxtService(&jwxtClient)
	jwxtHandler := controller.NewJwxtHandler(&jwxtService)

	newsService := service.NewNewsService()
	newsService.SetVpnClient(vpncasClient) // jwc 文章通过 VPN 代理获取
	newsHandler := controller.NewNewsHandler(newsService)

	userHandler := controller.NewUserHandler(&dormService, &jwxtService, &vpncasService)

	// 业务路由
	SetVpnCasRouter(router, vpncasHandler)
	SetNewsRouter(router, newsHandler)
	SetClassroomRouter(router, classroomHandler)
	SetLaundryRouter(router, laundryHandler)
	SetJwxtRouter(router, jwxtHandler)
	SetUserRouter(router, userHandler)
	SetDormRouter(router, dormHandler)
	SetElectricityRouter(router, electricityHandler)
}
