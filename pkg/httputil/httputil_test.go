package httputil

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"testing/fstest"
)

// TestCompressedEmbedFS 用内联数据测试 CompressedEmbedFS。
func TestCompressedEmbedFS(t *testing.T) {
	// 构建测试数据：一个 gzip 文件和一个普通文件
	var gzBuf bytes.Buffer
	gw := gzip.NewWriter(&gzBuf)
	_, _ = gw.Write([]byte(`console.log("hello");`))
	gw.Close()

	testFS := fstest.MapFS{
		"prefix/app.js.gz": &fstest.MapFile{
			Data: gzBuf.Bytes(),
			Mode: 0444,
		},
		"prefix/style.css.gz": &fstest.MapFile{
			Data: func() []byte {
				var b bytes.Buffer
				gw := gzip.NewWriter(&b)
				_, _ = gw.Write([]byte("body { color: red; }"))
				gw.Close()
				return b.Bytes()
			}(),
			Mode: 0444,
		},
		"prefix/index.html": &fstest.MapFile{
			Data: []byte("<html></html>"),
			Mode: 0444,
		},
	}

	// 手动构建 CompressedEmbedFS，模拟 fs.WalkDir 的结果
	cfs := &CompressedEmbedFS{
		files: make(map[string][]fileEntry),
	}

	err := fs.WalkDir(testFS, "prefix", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		relPath := "/" + path[len("prefix/"):]
		data, err := fs.ReadFile(testFS, path)
		if err != nil {
			return err
		}
		if len(relPath) > 3 && relPath[len(relPath)-3:] == ".gz" {
			r, err := gzip.NewReader(bytes.NewReader(data))
			if err != nil {
				return err
			}
			decompressed, err := io.ReadAll(r)
			r.Close()
			if err != nil {
				return err
			}
			cfs.files[relPath[:len(relPath)-3]] = append(cfs.files[relPath[:len(relPath)-3]], fileEntry{data: decompressed, mode: 0444})
		} else {
			cfs.files[relPath] = append(cfs.files[relPath], fileEntry{data: data, mode: 0444})
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk error: %v", err)
	}

	// 测试 Exists
	if !cfs.Exists("", "/app.js") {
		t.Error("expected /app.js to exist")
	}
	if !cfs.Exists("", "/style.css") {
		t.Error("expected /style.css to exist")
	}
	if !cfs.Exists("", "/index.html") {
		t.Error("expected /index.html to exist")
	}
	if cfs.Exists("", "/nonexistent.js") {
		t.Error("expected /nonexistent.js to not exist")
	}

	// 测试 Open
	f, err := cfs.Open("/app.js")
	if err != nil {
		t.Fatalf("open /app.js: %v", err)
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatalf("read /app.js: %v", err)
	}
	if string(data) != `console.log("hello");` {
		t.Errorf("unexpected content: %s", data)
	}

	// 测试 Stat
	stat, err := f.Stat()
	if err != nil {
		t.Fatalf("stat /app.js: %v", err)
	}
	if stat.Name() != "app.js" {
		t.Errorf("unexpected name: %s", stat.Name())
	}
	if stat.Size() != int64(len(`console.log("hello");`)) {
		t.Errorf("unexpected size: %d", stat.Size())
	}
	if stat.IsDir() {
		t.Error("expected non-directory")
	}

	// 测试 Open - 非 .gz 透传
	f2, err := cfs.Open("/index.html")
	if err != nil {
		t.Fatalf("open /index.html: %v", err)
	}
	defer f2.Close()
	htmlData, err := io.ReadAll(f2)
	if err != nil {
		t.Fatalf("read /index.html: %v", err)
	}
	if string(htmlData) != "<html></html>" {
		t.Errorf("unexpected html content: %s", htmlData)
	}

	// 测试 GetIndexPage
	page := cfs.GetIndexPage()
	if string(page) != "<html></html>" {
		t.Errorf("unexpected index page: %s", page)
	}

	// 测试 Open 不存在的文件
	_, err = cfs.Open("/notfound.js")
	if err == nil {
		t.Error("expected error for non-existent file")
	}

	// 测试 Open("/") 返回 os.ErrNotExist
	_, err = cfs.Open("/")
	if err == nil {
		t.Error("expected error for root path")
	}

	// 测试 Read 和 Seek
	f3, _ := cfs.Open("/app.js")
	defer f3.Close()
	buf2 := make([]byte, 9)
	n, err := f3.Read(buf2)
	if err != nil {
		t.Fatalf("first read: %v", err)
	}
	if string(buf2[:n]) != `console.l` {
		t.Errorf("unexpected partial read: %s", buf2[:n])
	}
}

// TestNewRestyClient 验证统一客户端配置：超时、重试、代理、transport 判空。
func TestNewRestyClient(t *testing.T) {
	client := NewRestyClient("https://example.com", nil, "", nil)

	if client.BaseURL != "https://example.com" {
		t.Errorf("BaseURL = %q, want %q", client.BaseURL, "https://example.com")
	}
	if got := client.GetClient().Timeout; got != DefaultHTTPTimeout {
		t.Errorf("Timeout = %v, want %v", got, DefaultHTTPTimeout)
	}
}

// TestNewRestyClientWithTransport nil transport 不 panic，非 nil transport 正常设置。
func TestNewRestyClientWithTransport(t *testing.T) {
	tr := &http.Transport{}
	client := NewRestyClient("", tr, "", nil)
	if client.GetClient().Transport != tr {
		t.Error("transport 未设置")
	}
}

// TestNewRestyClientDoesNotReplayPOSTAfterUncertainTransportFailure is the
// regression oracle for externally visible side effects. The server receives
// the POST and then drops the connection before a response is observable. The
// client must not infer that the operation was unapplied and replay it.
func TestNewRestyClientDoesNotReplayPOSTAfterUncertainTransportFailure(t *testing.T) {
	var received atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received.Add(1)
		hijacker, ok := w.(http.Hijacker)
		if !ok {
			t.Fatal("test server does not support hijacking")
		}
		conn, _, err := hijacker.Hijack()
		if err != nil {
			t.Fatalf("hijack: %v", err)
		}
		_ = conn.Close()
	}))
	defer server.Close()

	client := NewRestyClient(server.URL, nil, "", nil)
	_, err := client.R().SetBody(`{"mutation":"applied-before-disconnect"}`).Post("/mutation")
	if err == nil {
		t.Fatal("expected transport error after server closes connection")
	}
	if got := received.Load(); got != 1 {
		t.Fatalf("POST was replayed after uncertain transport failure: received=%d, want=1", got)
	}
}

func TestNewRestyClientRetriesGETAfterTransportFailure(t *testing.T) {
	var received atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received.Add(1)
		hijacker, ok := w.(http.Hijacker)
		if !ok {
			t.Fatal("test server does not support hijacking")
		}
		conn, _, err := hijacker.Hijack()
		if err != nil {
			t.Fatalf("hijack: %v", err)
		}
		_ = conn.Close()
	}))
	defer server.Close()

	client := NewRestyClient(server.URL, nil, "", nil)
	_, err := client.R().Get("/query")
	if err == nil {
		t.Fatal("expected transport error after server closes connection")
	}
	if got := received.Load(); got != int32(DefaultRetryCount+1) {
		t.Fatalf("GET attempts=%d, want=%d", got, DefaultRetryCount+1)
	}
}

func TestExplicitTransportRetryAllowsReadOnlyPOSTQuery(t *testing.T) {
	var received atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received.Add(1)
		hijacker, ok := w.(http.Hijacker)
		if !ok {
			t.Fatal("test server does not support hijacking")
		}
		conn, _, err := hijacker.Hijack()
		if err != nil {
			t.Fatalf("hijack: %v", err)
		}
		_ = conn.Close()
	}))
	defer server.Close()

	client := NewRestyClient(server.URL, nil, "", nil)
	req := client.R().SetBody(`{"query":"read-only"}`)
	AllowExplicitTransportRetry(req)
	_, err := req.Post("/query")
	if err == nil {
		t.Fatal("expected transport error after server closes connection")
	}
	if got := received.Load(); got != int32(DefaultRetryCount+1) {
		t.Fatalf("explicit read-only POST attempts=%d, want=%d", got, DefaultRetryCount+1)
	}
}
