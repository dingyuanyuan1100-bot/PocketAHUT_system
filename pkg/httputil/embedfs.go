package httputil

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CompressedEmbedFS 从嵌入的 .gz 文件构建内存文件系统，启动时解压所有文件。
type CompressedEmbedFS struct {
	files map[string][]fileEntry
}

type fileEntry struct {
	data []byte
	mode fs.FileMode
}

// NewCompressedEmbedFS 从文件系统中读取所有 .gz 文件，
// 解压后构建为内存文件系统。非 .gz 文件直接透传。
func NewCompressedEmbedFS(compressed fs.FS, prefix string) (*CompressedEmbedFS, error) {
	files := make(map[string][]fileEntry)

	err := fs.WalkDir(compressed, prefix, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		// 计算相对于 prefix 的路径
		relPath := strings.TrimPrefix(path, prefix)
		if relPath == "" {
			return nil
		}
		relPath = "/" + strings.TrimLeft(relPath, "/")

		info, err := d.Info()
		if err != nil {
			return fmt.Errorf("stat %s: %w", path, err)
		}

		raw, err := fs.ReadFile(compressed, path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}

		if strings.HasSuffix(path, ".gz") {
			// 解压 .gz 文件，去掉 .gz 后缀作为最终路径
			reader, err := gzip.NewReader(bytes.NewReader(raw))
			if err != nil {
				return fmt.Errorf("decompress %s: %w", path, err)
			}
			decompressed, err := io.ReadAll(reader)
			reader.Close()
			if err != nil {
				return fmt.Errorf("read decompressed %s: %w", path, err)
			}
			relPath = strings.TrimSuffix(relPath, ".gz")
			files[relPath] = append(files[relPath], fileEntry{data: decompressed, mode: info.Mode()})
		} else {
			// 非 .gz 文件直接透传
			files[relPath] = append(files[relPath], fileEntry{data: raw, mode: info.Mode()})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk compressed dir %s: %w", prefix, err)
	}

	return &CompressedEmbedFS{files: files}, nil
}

// Exists 实现 static.ServeFileSystem 接口。
func (cfs *CompressedEmbedFS) Exists(prefix string, path string) bool {
	_, ok := cfs.files[path]
	return ok
}

// Open 实现 http.FileSystem 接口。
func (cfs *CompressedEmbedFS) Open(name string) (http.File, error) {
	if name == "/" {
		return nil, os.ErrNotExist
	}
	entries, ok := cfs.files[name]
	if !ok {
		return nil, os.ErrNotExist
	}
	e := entries[0]
	return &compressedFile{
		name:    filepath.Base(name),
		content: e.data,
		size:    int64(len(e.data)),
		reader:  bytes.NewReader(e.data),
	}, nil
}

// GetIndexPage 从内存文件系统中读取 index.html 内容。
func (cfs *CompressedEmbedFS) GetIndexPage() []byte {
	entries, ok := cfs.files["/index.html"]
	if !ok || len(entries) == 0 {
		return nil
	}
	return entries[0].data
}

// compressedFile 实现 http.File 接口。
// 每次 Open 都会创建独立的 bytes.Reader，因此同一实例不会被并发访问。
type compressedFile struct {
	name    string
	content []byte
	size    int64
	reader  *bytes.Reader
}

func (cf *compressedFile) Stat() (fs.FileInfo, error) {
	return &compressedFileInfo{name: cf.name, size: cf.size}, nil
}

func (cf *compressedFile) Read(p []byte) (n int, err error) {
	return cf.reader.Read(p)
}

func (cf *compressedFile) Close() error { return nil }

func (cf *compressedFile) Seek(offset int64, whence int) (int64, error) {
	return cf.reader.Seek(offset, whence)
}

func (cf *compressedFile) Readdir(count int) ([]fs.FileInfo, error) {
	return nil, os.ErrInvalid
}

// compressedFileInfo 实现 fs.FileInfo 接口。
type compressedFileInfo struct {
	name string
	size int64
}

func (fi *compressedFileInfo) Name() string       { return fi.name }
func (fi *compressedFileInfo) Size() int64        { return fi.size }
func (fi *compressedFileInfo) Mode() fs.FileMode  { return 0o444 }
func (fi *compressedFileInfo) ModTime() time.Time { return time.Time{} }
func (fi *compressedFileInfo) IsDir() bool        { return false }
func (fi *compressedFileInfo) Sys() any           { return nil }
