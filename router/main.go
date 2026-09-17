package router

import (
	"net/http"
	"strings"

	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
	"github.com/leehainuo/coco"
)

// SetRouter 注册全局路由。
func SetRouter(router *gin.Engine, registrants []Registrant, adminFS *httputil.CompressedEmbedFS, statusFS *httputil.CompressedEmbedFS) {
	// 最先注册：内部构建产物（内容哈希文件名）加长缓存，覆盖后续注册的全部路由与 NoRoute。
	router.Use(cacheImmutableAssets())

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

	// NoRoute 不在任何路由组内，没有组级限流；不在此处兜底则未认证的
	// /api/* 探测可以无限制造新 path（每个 path 都会在错误聚合缓存里占一个条目）。
	noRouteLimiter := middleware.PublicRateLimit()

	apiPaths := newAPIPathMatcher(router.Routes())

	router.Use(static.Serve("/", adminFS))
	router.NoRoute(func(c *gin.Context) {
		// API 路径及独立页面不走 SPA fallback
		if apiPaths.matches(c.Request.URL.Path) {
			noRouteLimiter(c)
			if c.IsAborted() {
				return
			}
			// 走统一响应信封，避免客户端因缺 errorCode 只能降级成通用「请求失败」。
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeNotFound, "接口不存在"))
			return
		}
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/html; charset=utf-8", adminIndexPage)
	})
}

// apiPathMatcher 判断未匹配请求是否属于「应当 404 而非回 SPA 首页」的路径。
// SPA 静态资源与前端路由不走此分支，因此不计入限流。
//
// 前缀的唯一来源是路由表：各模块在自己的 RegisterRoutes 里声明分组前缀，
// 此处从已注册路由派生，避免出现第二份需要手工同步的清单。
type apiPathMatcher struct {
	// apiSegments 首段路径 → 该前缀下存在已注册的 API 路由（如 /dorm/buildings → "dorm"）。
	apiSegments map[string]struct{}
}

// nonModuleAPIPrefixes 未注册为路由组、但仍须回 JSON 404 的前缀。
// 除此之外不应再新增：能在路由表里表达的，一律由派生得到。
var nonModuleAPIPrefixes = []string{"/api/"}

func newAPIPathMatcher(routes gin.RoutesInfo) *apiPathMatcher {
	segments := make(map[string]struct{}, len(routes))
	for _, route := range routes {
		segment, _, _ := strings.Cut(strings.TrimPrefix(route.Path, "/"), "/")
		if segment != "" {
			segments[segment] = struct{}{}
		}
	}
	return &apiPathMatcher{apiSegments: segments}
}

// matches 判断请求路径是否为 API 路径。
// 参数为 URL.Path（不含 query），故无需再解析查询串。
//
// 只有「已注册前缀 + 至少一段子路径」才算 API：裸前缀（/admin、/dorm）仍回 SPA 首页，
// 因为无路由注册的裸前缀正是前端入口的形态（如管理后台 /admin）。
func (m *apiPathMatcher) matches(path string) bool {
	for _, prefix := range nonModuleAPIPrefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	segment, rest, hasSubPath := strings.Cut(strings.TrimPrefix(path, "/"), "/")
	if !hasSubPath || rest == "" {
		return false
	}
	_, ok := m.apiSegments[segment]
	return ok
}

// immutableAssetsPrefixes 构建产物目录：文件名含内容哈希，内容变则 URL 变，可安全长缓存。
var immutableAssetsPrefixes = []string{"/assets/", "/status/assets/"}

// cacheImmutableAssets 给带内容哈希的构建产物加 immutable 长缓存。
// 这些文件此前无任何 Cache-Control，浏览器每次访问都重新下载（index.html 已单独设 no-cache）。
func cacheImmutableAssets() gin.HandlerFunc {
	return func(c *gin.Context) {
		if isImmutableAssetPath(c.Request.URL.Path) {
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		}
		c.Next()
	}
}

// isImmutableAssetPath 判断请求路径是否为带哈希的构建产物。
func isImmutableAssetPath(path string) bool {
	for _, prefix := range immutableAssetsPrefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}
