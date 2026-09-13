package router

import (
	"net/http"
	"strings"

	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
	"github.com/leehainuo/coco"
)

// SetRouter 注册全局路由。
func SetRouter(router *gin.Engine, registrants []Registrant, adminFS *httputil.CompressedEmbedFS, statusFS *httputil.CompressedEmbedFS) {
	// API 文档 (Coco)
	docsRouter := coco.New("docs/swagger.json",
		coco.Title("Campus API 文档"),
		coco.Theme("auto"),
		coco.Lang("zh"),
	)
	router.GET("/docs/*any", gin.WrapH(docsRouter))

	// /status 公开监控页面
	statusIndexPage := statusFS.GetIndexPage()
	router.GET("/status", func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/html; charset=utf-8", statusIndexPage)
	})
	router.StaticFS("/status/", statusFS)

	// 业务路由 — 逐模块注册
	for _, reg := range registrants {
		reg(router)
	}

	// 管理后台 SPA
	adminIndexPage := adminFS.GetIndexPage()

	router.Use(static.Serve("/", adminFS))
	router.NoRoute(func(c *gin.Context) {
		// API 路径及独立页面不走 SPA fallback
		if strings.HasPrefix(c.Request.RequestURI, "/admin/") ||
			strings.HasPrefix(c.Request.RequestURI, "/api/") ||
			strings.HasPrefix(c.Request.RequestURI, "/campus-map/") ||
			strings.HasPrefix(c.Request.RequestURI, "/docs") ||
			strings.HasPrefix(c.Request.RequestURI, "/status") {
			// 走统一响应信封，避免客户端因缺 errorCode 只能降级成通用「请求失败」。
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeNotFound, "接口不存在"))
			return
		}
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/html; charset=utf-8", adminIndexPage)
	})
}
