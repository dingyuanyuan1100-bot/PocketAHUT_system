package router

import (
	"io/fs"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/domye/campus/assets"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// newMapFrontend 用内存文件系统构造 Frontend（dir 前缀 + index.html + 一个静态资源）。
func newMapFrontend(t *testing.T) *Frontend {
	t.Helper()
	f, err := NewFrontend(fstest.MapFS{
		"dist/index.html":          &fstest.MapFile{Data: []byte("<html>admin</html>")},
		"dist/assets/index-abc.js": &fstest.MapFile{Data: []byte("console.log(1)")},
	}, "dist")
	require.NoError(t, err)
	return f
}

// buildTarget 一个内嵌前端产物的目标。
type buildTarget struct {
	name string
	fsys fs.FS
	dir  string
}

// realBuildTargets 两个真实内嵌产物目标。
func realBuildTargets() []buildTarget {
	return []buildTarget{
		{"admin", assets.AdminBuildFS, "web/admin/dist"},
		{"status", assets.StatusBuildFS, "web/status/dist"},
	}
}

// requireRealFrontend 断言真实前端产物已就位，并返回其视图。
//
// dist 被 gitignore，embed 目录在干净检出时只有占位的 index.html（无 assets/）。
// 产物缺失时报出可执行的修复步骤，而不是让上层抛出晦涩的 "file does not exist"。
func requireRealFrontend(t *testing.T, b buildTarget) *Frontend {
	t.Helper()
	if _, err := fs.ReadDir(b.fsys, b.dir+"/assets"); err != nil {
		t.Fatalf("%s 前端产物缺失（embed 内 %s/assets 不存在）——请先构建前端："+
			"本地 `make build`；CI 需在断言前把 web/*/dist 同步进 assets/web/*/dist", b.name, b.dir)
	}
	frontend, err := NewFrontend(b.fsys, b.dir)
	require.NoError(t, err)
	return frontend
}

// TestNewFrontendReadsIndex index.html 内容成为 SPA fallback 与 /status 的首页。
func TestNewFrontendReadsIndex(t *testing.T) {
	require.Equal(t, "<html>admin</html>", string(newMapFrontend(t).IndexPage()))
}

// TestNewFrontendRejectsMissingDirOrIndex 资源目录无 index.html 时必须构造失败，
// 而不是启动后返回空白页。
func TestNewFrontendRejectsMissingDirOrIndex(t *testing.T) {
	_, err := NewFrontend(fstest.MapFS{"dist/app.js": &fstest.MapFile{Data: []byte("x")}}, "dist")
	require.Error(t, err)

	_, err = NewFrontend(fstest.MapFS{}, "nope")
	require.Error(t, err)
}

// TestOpenServesFileAndRejectsDirectories 关键语义：普通文件可服务，
// 目录（含 "/"）一律视为不存在——否则 http.FileServer 会绕过 NoRoute 直出
// index.html 并丢掉 no-cache，浏览器缓存旧 index 后会去请求已删除的哈希资源。
func TestOpenServesFileAndRejectsDirectories(t *testing.T) {
	f := newMapFrontend(t)

	file, err := f.Open("/assets/index-abc.js")
	require.NoError(t, err)
	t.Cleanup(func() { _ = file.Close() })
	info, err := file.Stat()
	require.NoError(t, err)
	require.False(t, info.IsDir())

	for _, dir := range []string{"/", "/assets"} {
		_, err := f.Open(dir)
		require.ErrorIs(t, err, os.ErrNotExist, "目录请求 %q 应视为不存在", dir)
	}
}

// TestExistsDrivesStaticServe static.Serve 中间件按 Exists 决定是否接管请求。
func TestExistsDrivesStaticServe(t *testing.T) {
	f := newMapFrontend(t)

	require.True(t, f.Exists("/", "/assets/index-abc.js"))
	require.False(t, f.Exists("/", "/assets/missing.js"))
	require.False(t, f.Exists("/", "/"), "根路径必须交给 SPA fallback")
	require.False(t, f.Exists("/", "/some-spa-route"), "前端路由必须交给 SPA fallback")
}

// TestFrontendServesRealAdminBuild 用真实 embed 产物验证端到端可用性：
// 这是无法启动进程时的替代验证——确认 dist 里是可直接服务的原始文件，
// 而不是需要预解压的 .gz。
func TestFrontendServesRealAdminBuild(t *testing.T) {
	for _, build := range realBuildTargets() {
		frontend := requireRealFrontend(t, build)
		require.NotEmpty(t, frontend.IndexPage(), "%s: index.html 不应为空", build.name)

		entries, err := fs.ReadDir(build.fsys, build.dir+"/assets")
		require.NoError(t, err, "%s: dist 下应有 assets 目录", build.name)
		require.NotEmpty(t, entries, "%s: assets 不应为空", build.name)

		name := entries[0].Name()
		require.NotContains(t, name, ".gz", "%s: 不应再产出预压缩文件", build.name)
		require.True(t, frontend.Exists("/", "/assets/"+name), "%s: %s 应可服务", build.name, name)

		file, err := frontend.Open("/assets/" + name)
		require.NoError(t, err)
		_, err = file.Stat()
		require.NoError(t, err)
		require.NoError(t, file.Close())
	}
}

// TestRealAssetsServedWithCorrectContentType 真实 embed 产物以正确 MIME 与缓存头提供。
//
// 这是无法启动进程时的替代验证，覆盖本次改造最核心的风险：若 dist 里仍是预压缩的
// .gz，浏览器会收到 application/gzip 而不是可执行的 JS，前端直接白屏。
func TestRealAssetsServedWithCorrectContentType(t *testing.T) {
	admin := requireRealFrontend(t, buildTarget{"admin", assets.AdminBuildFS, "web/admin/dist"})
	status := requireRealFrontend(t, buildTarget{"status", assets.StatusBuildFS, "web/status/dist"})

	engine := gin.New()
	SetRouter(engine, nil, admin, status)

	entries, err := fs.ReadDir(assets.AdminBuildFS, "web/admin/dist/assets")
	require.NoError(t, err)
	js := ""
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".js") {
			js = e.Name()
			break
		}
	}
	require.NotEmpty(t, js, "admin dist 中应有 JS 产物")

	asset := doGet(engine, "/assets/"+js)
	require.Equal(t, http.StatusOK, asset.Code)
	require.Contains(t, asset.Header().Get("Content-Type"), "javascript",
		"构建产物必须以脚本 MIME 提供，而非 application/gzip")
	require.Equal(t, "public, max-age=31536000, immutable", asset.Header().Get("Cache-Control"))

	root := doGet(engine, "/")
	require.Equal(t, http.StatusOK, root.Code)
	require.Contains(t, root.Header().Get("Content-Type"), "text/html")
	require.Equal(t, "no-cache", root.Header().Get("Cache-Control"),
		"根路径必须回落 SPA 首页且不可长缓存")
}

// TestEmbeddedIndexReferencesResolve index.html 引用的每个构建产物都必须存在于 embed 中。
//
// 覆盖「只同步了 index.html 而漏了 assets/」或「index 与产物不同步」这类故障：
// 它们在启动期与任何日志里都没有征兆，只表现为前端 404 白屏。
// 旧方案下这里曾真实潜伏——仓库提交的 index.html 引用 index-CcdjOUak.js，
// 而磁盘产物是 index-B1oMahUN.js.gz。
func TestEmbeddedIndexReferencesResolve(t *testing.T) {
	for _, build := range realBuildTargets() {
		frontend := requireRealFrontend(t, build)

		refs := assetRefs(frontend.IndexPage())
		require.NotEmpty(t, refs, "%s: index.html 应引用构建产物", build.name)
		joined := strings.Join(refs, " ")
		require.Contains(t, joined, ".js", "%s: 应解析出脚本引用（否则提取逻辑静默失效）", build.name)
		require.Contains(t, joined, ".css", "%s: 应解析出样式引用", build.name)
		for _, ref := range refs {
			require.True(t, frontend.Exists("/", ref),
				"%s: index.html 引用的 %s 在 embed 中不存在", build.name, ref)
		}
	}
}

// assetRefs 从 index.html 中提取构建产物路径，归一化为 FS 根相对路径（/assets/...）。
func assetRefs(index []byte) []string {
	matches := regexp.MustCompile(`(?:src|href)="([^"]*assets/[^"]+)"`).FindAllStringSubmatch(string(index), -1)
	refs := make([]string, 0, len(matches))
	for _, m := range matches {
		if i := strings.Index(m[1], "assets/"); i >= 0 {
			refs = append(refs, "/"+m[1][i:])
		}
	}
	return refs
}
