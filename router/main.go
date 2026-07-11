package router

import (
	"embed"

	"github.com/domye/campus/internal/campusmap"
	"github.com/domye/campus/internal/canteen"
	"github.com/domye/campus/internal/classroom"
	"github.com/domye/campus/internal/comment"
	"github.com/domye/campus/internal/dorm"
	"github.com/domye/campus/internal/electricity"
	"github.com/domye/campus/internal/jwxt"
	"github.com/domye/campus/internal/laundry"
	"github.com/domye/campus/internal/library"
	"github.com/domye/campus/internal/news"
	"github.com/domye/campus/internal/notification"
	"github.com/domye/campus/internal/scheduler"
	"github.com/domye/campus/internal/stats"
	"github.com/domye/campus/internal/user"
	"github.com/gin-gonic/gin"
	"github.com/leehainuo/coco"
)

// Dependencies 路由装配依赖集合
type Dependencies struct {
	DormHandler        *dorm.Handler
	LaundryHandler     *laundry.Handler
	ElectricityHandler *electricity.Handler
	ClassroomHandler   *classroom.Handler
	JwxtHandler        *jwxt.Handler
	NewsHandler        *news.Handler
	StatsHandler       *stats.Handler
	CanteenHandler     *canteen.Handler
	CampusMapHandler   *campusmap.Handler
	LibraryHandler     *library.Handler

	UserHandler         *user.Handler
	NotificationHandler *notification.Handler
	CommentHandler      *comment.Handler
	TaskHandler         *scheduler.Handler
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
	stats.RegisterRoutes(router, deps.StatsHandler)
	news.RegisterRoutes(router, deps.NewsHandler)
	classroom.RegisterRoutes(router, deps.ClassroomHandler)
	laundry.RegisterRoutes(router, deps.LaundryHandler)
	jwxt.RegisterRoutes(router, deps.JwxtHandler)
	dorm.RegisterRoutes(router, deps.DormHandler)
	electricity.RegisterRoutes(router, deps.ElectricityHandler)
	canteen.RegisterRoutes(router, deps.CanteenHandler)
	campusmap.RegisterRoutes(router, deps.CampusMapHandler)
	library.RegisterRoutes(router, deps.LibraryHandler)
	notification.RegisterRoutes(router, deps.NotificationHandler)
	comment.RegisterRoutes(router, deps.CommentHandler)
	scheduler.RegisterRoutes(router, deps.TaskHandler)
	user.RegisterRoutes(router, deps.UserHandler)

	// 管理后台前端（SPA，嵌在 Go 二进制中）
	SetAdminWebRouter(router, deps.AdminFS, deps.AdminIndexPage)
}
