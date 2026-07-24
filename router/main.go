package router

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"

	"github.com/domye/campus/pkg/httputil"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
	"github.com/leehainuo/coco"
)

// SetRouter 注册全局路由。
func SetRouter(router *gin.Engine, registrants []Registrant, adminFS embed.FS, adminIndexPage []byte, statusBuildFS embed.FS, statusIndexPage []byte) {
	// API 文档 (Coco)
	docsRouter := coco.New("docs/swagger.json",
		coco.Title("Campus API 文档"),
		coco.Theme("auto"),
		coco.Lang("zh"),
	)
	router.GET("/docs/*any", gin.WrapH(docsRouter))

	// /status 公开监控页面
	statusSubFS, err := fs.Sub(statusBuildFS, "web/status/dist")
	if err != nil {
		panic("status embed FS: " + err.Error())
	}
	router.GET("/status", func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/html; charset=utf-8", statusIndexPage)
	})
	router.StaticFS("/status/", http.FS(statusSubFS))

	// 业务路由 — 逐模块注册
	for _, reg := range registrants {
		reg(router)
	}

	// 管理后台 SPA
	SetAdminWebRouter(router, adminFS, adminIndexPage)
}

// SetAdminWebRouter 嵌入并托管管理后台前端 SPA
func SetAdminWebRouter(router *gin.Engine, buildFS embed.FS, indexPage []byte) {
	adminSub := httputil.EmbedFolder(buildFS, "web/admin/dist")

	router.Use(static.Serve("/", adminSub))
	router.NoRoute(func(c *gin.Context) {
		// API 路径及独立页面不走 SPA fallback
		if strings.HasPrefix(c.Request.RequestURI, "/admin/") ||
			strings.HasPrefix(c.Request.RequestURI, "/api/") ||
			strings.HasPrefix(c.Request.RequestURI, "/campus-map/") ||
			strings.HasPrefix(c.Request.RequestURI, "/docs") ||
			strings.HasPrefix(c.Request.RequestURI, "/status") {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": "not found",
			})
			return
		}
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexPage)
	})
}
