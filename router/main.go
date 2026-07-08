package router

import (
	"embed"

	"github.com/domye/campus/controller"
	"github.com/gin-gonic/gin"
	"github.com/leehainuo/coco"
)

// Dependencies 路由装配依赖集合，避免 router 直接依赖 client factory。
type Dependencies struct {
	DormHandler        *controller.DormHandler
	LaundryHandler     *controller.LaundryHandler
	ElectricityHandler *controller.ElectricityHandler
	ClassroomHandler   *controller.ClassroomHandler
	JwxtHandler        *controller.JwxtHandler
	NewsHandler        *controller.NewsHandler
	StatsHandler       *controller.StatsHandler
	CanteenHandler     *controller.CanteenHandler
	LibraryHandler     *controller.LibraryHandler

	UserHandler         *controller.UserHandler
	EmailVerifyHandler  *controller.EmailVerifyHandler
	AuthHandler         *controller.AuthHandler
	NotificationHandler *controller.NotificationHandler
	CommentHandler      *controller.CommentHandler
	TaskHandler         *controller.TaskHandler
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
	SetAuthRouter(router, deps.AuthHandler)
	SetDormRouter(router, deps.DormHandler)
	SetElectricityRouter(router, deps.ElectricityHandler)
	SetCanteenRouter(router, deps.CanteenHandler)
	SetLibraryRouter(router, deps.LibraryHandler)
	SetNotificationRouter(router, deps.NotificationHandler)
	SetCommentRouter(router, deps.CommentHandler)
	SetTaskRouter(router, deps.TaskHandler)
	// 管理后台前端（SPA，嵌在 Go 二进制中）
	SetAdminWebRouter(router, deps.AdminFS, deps.AdminIndexPage)
}
