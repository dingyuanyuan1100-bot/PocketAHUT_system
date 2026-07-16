package router

import (
	"embed"
	"net/http"
	"strings"

	"github.com/domye/campus/pkg/httputil"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
)

// SetAdminWebRouter 嵌入并托管管理后台前端 SPA
// 访问域名 / 时自动显示管理后台界面（API 路径不受影响）
func SetAdminWebRouter(router *gin.Engine, buildFS embed.FS, indexPage []byte) {
	adminFS := httputil.EmbedFolder(buildFS, "web/admin/dist")

	router.Use(static.Serve("/", adminFS))
	router.NoRoute(func(c *gin.Context) {
		// API 路径不走 SPA fallback
		if strings.HasPrefix(c.Request.RequestURI, "/admin/") ||
			strings.HasPrefix(c.Request.RequestURI, "/api/") ||
			strings.HasPrefix(c.Request.RequestURI, "/campus-map/") ||
			strings.HasPrefix(c.Request.RequestURI, "/uploads/") ||
			strings.HasPrefix(c.Request.RequestURI, "/docs") {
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
