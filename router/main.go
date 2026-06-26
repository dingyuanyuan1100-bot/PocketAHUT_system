package router

import (
	"embed"

	"github.com/domye/campus/controller"
	"github.com/gin-gonic/gin"
	"github.com/leehainuo/coco"
)

// Dependencies 路由装配依赖集合，避免 router 直接依赖 client factory。
type Dependencies struct {
	DormHandler         *controller.DormHandler
	LaundryHandler      *controller.LaundryHandler
	ElectricityHandler  *controller.ElectricityHandler
	ClassroomHandler    *controller.ClassroomHandler
	JwxtHandler         *controller.JwxtHandler
	NewsHandler         *controller.NewsHandler
	StatsHandler        *controller.StatsHandler
	CafeteriaHandler    *controller.CafeteriaHandler
	VoteHandler         *controller.VoteHandler
	UserHandler         *controller.UserHandler
	VpnCasHandler       *controller.VpnCasHandler
	EmailVerifyHandler  *controller.EmailVerifyHandler
	NotificationHandler *controller.NotificationHandler
	AdminFS             embed.FS
	AdminIndexPage      []byte
}

func SetRouter(router *gin.Engine, deps Dependencies) {
	// API 文档 (Coco)
	docsRouter := coco.New("docs/swagger.json",
		coco.Title("Campus API 文档"),
		coco.Theme("auto"),
		coco.Lang("zh"),
	)
	router.GET("/docs/*any", gin.WrapH(docsRouter))

	// 业务路由
	SetStatsRouter(router, deps.StatsHandler)
	SetNewsRouter(router, deps.NewsHandler)
	SetClassroomRouter(router, deps.ClassroomHandler)
	SetLaundryRouter(router, deps.LaundryHandler)
	SetJwxtRouter(router, deps.JwxtHandler)
	SetUserRouter(router, deps.UserHandler)
	SetEmailVerifyRouter(router, deps.EmailVerifyHandler)
	SetDormRouter(router, deps.DormHandler)
	SetElectricityRouter(router, deps.ElectricityHandler)
	SetCafeteriaRouter(router, deps.CafeteriaHandler)
	SetVoteRouter(router, deps.VoteHandler)
	SetNotificationRouter(router, deps.NotificationHandler)
	SetVpnCasRouter(router, deps.VpnCasHandler)
	// 管理后台前端（SPA，嵌在 Go 二进制中）
	SetAdminWebRouter(router, deps.AdminFS, deps.AdminIndexPage)
}
