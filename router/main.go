package router

import (
	"embed"

	canteenInterfaces "github.com/domye/campus/internal/canteen/interfaces"
	classroomInterfaces "github.com/domye/campus/internal/classroom/interfaces"
	commentInterfaces "github.com/domye/campus/internal/comment/interfaces"
	dormInterfaces "github.com/domye/campus/internal/dorm/interfaces"
	electricityInterfaces "github.com/domye/campus/internal/electricity/interfaces"
	jwxtInterfaces "github.com/domye/campus/internal/jwxt/interfaces"
	laundryInterfaces "github.com/domye/campus/internal/laundry/interfaces"
	libInterfaces "github.com/domye/campus/internal/library/interfaces"
	newsInterfaces "github.com/domye/campus/internal/news/interfaces"
	notificationInterfaces "github.com/domye/campus/internal/notification/interfaces"
	schedulerInterfaces "github.com/domye/campus/internal/scheduler/interfaces"
	statsInterfaces "github.com/domye/campus/internal/stats/interfaces"
	userInterfaces "github.com/domye/campus/internal/user/interfaces"
	"github.com/gin-gonic/gin"
	"github.com/leehainuo/coco"
)

// Dependencies 路由装配依赖集合
type Dependencies struct {
	DormHandler        *dormInterfaces.Handler
	LaundryHandler     *laundryInterfaces.Handler
	ElectricityHandler *electricityInterfaces.Handler
	ClassroomHandler   *classroomInterfaces.Handler
	JwxtHandler        *jwxtInterfaces.Handler
	NewsHandler        *newsInterfaces.Handler
	StatsHandler       *statsInterfaces.Handler
	CanteenHandler     *canteenInterfaces.Handler
	LibraryHandler     *libInterfaces.Handler

	UserHandler         *userInterfaces.Handler
	NotificationHandler *notificationInterfaces.Handler
	CommentHandler      *commentInterfaces.Handler
	TaskHandler         *schedulerInterfaces.Handler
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
	statsInterfaces.RegisterRoutes(router, deps.StatsHandler)
	newsInterfaces.RegisterRoutes(router, deps.NewsHandler)
	classroomInterfaces.RegisterRoutes(router, deps.ClassroomHandler)
	laundryInterfaces.RegisterRoutes(router, deps.LaundryHandler)
	jwxtInterfaces.RegisterRoutes(router, deps.JwxtHandler)
	dormInterfaces.RegisterRoutes(router, deps.DormHandler)
	electricityInterfaces.RegisterRoutes(router, deps.ElectricityHandler)
	canteenInterfaces.RegisterRoutes(router, deps.CanteenHandler)
	libInterfaces.RegisterRoutes(router, deps.LibraryHandler)
	notificationInterfaces.RegisterRoutes(router, deps.NotificationHandler)
	commentInterfaces.RegisterRoutes(router, deps.CommentHandler)
	schedulerInterfaces.RegisterRoutes(router, deps.TaskHandler)
	userInterfaces.RegisterRoutes(router, deps.UserHandler)

	// 管理后台前端（SPA，嵌在 Go 二进制中）
	SetAdminWebRouter(router, deps.AdminFS, deps.AdminIndexPage)
}
