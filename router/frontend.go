package router

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"

	"github.com/gin-contrib/static"
)

// Frontend 内嵌前端产物视图：静态文件系统 + 首页内容。
//
// 取代原 httputil.CompressedEmbedFS：那个实现把构建期 gzip 的产物在启动时全部解压
// 进内存，再由全局 Gzip 中间件按请求重新压缩——中间两步是纯开销。现在直接服务
// embed 里的原始文件，压缩交给中间件。
type Frontend struct {
	files http.FileSystem
	index []byte
}

// NewFrontend 打开 embedFS 的 dir 子目录作为前端资源根，并读取其 index.html。
func NewFrontend(embedFS fs.FS, dir string) (*Frontend, error) {
	sub, err := fs.Sub(embedFS, dir)
	if err != nil {
		return nil, fmt.Errorf("打开前端资源目录 %s: %w", dir, err)
	}
	index, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		return nil, fmt.Errorf("读取 %s/index.html: %w", dir, err)
	}
	return &Frontend{files: http.FS(sub), index: index}, nil
}

// IndexPage 返回 index.html 内容。
// 由 /status 首页与 SPA fallback 共用，两处都显式设 no-cache。
func (f *Frontend) IndexPage() []byte { return f.index }

// Open 实现 http.FileSystem。
//
// 与裸 http.FS 的差异：目录请求（含 "/"）一律视为不存在，交给 NoRoute 的 SPA fallback。
// 否则 http.FileServer 会直接吐出 index.html 且不经过 NoRoute，于是丢掉 no-cache——
// 浏览器缓存住旧 index 后会去请求已被删除的哈希资源，前端白屏。
func (f *Frontend) Open(name string) (http.File, error) {
	file, err := f.files.Open(name)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	if info.IsDir() {
		_ = file.Close()
		return nil, os.ErrNotExist
	}
	return file, nil
}

// Exists 实现 static.ServeFileSystem，供 static.Serve 中间件判定是否接管该请求。
func (f *Frontend) Exists(_ string, path string) bool {
	_, err := f.Open(path)
	return err == nil
}

var _ static.ServeFileSystem = (*Frontend)(nil)
