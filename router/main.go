package router

import (
	"embed"

	"github.com/gin-gonic/gin"
	"github.com/leehainuo/coco"
)

// SetRouter 注册全局路由：Swagger 文档 → 业务路由 → 管理后台 SPA。
func SetRouter(router *gin.Engine, registrants []Registrant, adminFS embed.FS, adminIndexPage []byte) {
	// API 文档 (Coco)
	docsRouter := coco.New("docs/swagger.json",
		coco.Title("Campus API 文档"),
		coco.Theme("auto"),
		coco.Lang("zh"),
	)
	router.GET("/docs/*any", gin.WrapH(docsRouter))

	// 业务路由 — 逐模块注册
	for _, reg := range registrants {
		reg(router)
	}

	// 管理后台前端（SPA，嵌在 Go 二进制中）
	SetAdminWebRouter(router, adminFS, adminIndexPage)
}
