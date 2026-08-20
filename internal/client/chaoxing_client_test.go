package client

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/domye/campus/internal/testutil"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newChaoxingClient 构造指向测试 server 的 ChaoxingClient（硬编码域名走路由 transport）。
func newChaoxingClient(t *testing.T, srv *httptest.Server) *ChaoxingClient {
	t.Helper()
	tr := testutil.NewRoutingTransport(t, srv)
	return &ChaoxingClient{
		BaseClient:  NewBaseClient(resty.New().SetTransport(tr).SetTimeout(5 * time.Second)),
		loginResty: resty.New().SetTransport(tr).SetTimeout(5 * time.Second).SetRedirectPolicy(resty.NoRedirectPolicy()),
	}
}

// TestEncryptChaoxingAndPkcs7Pad 加密可逆（AES-CBC IV=Key）且 PKCS7 填充正确。
func TestEncryptChaoxingAndPkcs7Pad(t *testing.T) {
	enc, err := encryptChaoxing("student-123")
	require.NoError(t, err)

	raw, err := base64.StdEncoding.DecodeString(enc)
	require.NoError(t, err)
	require.Equal(t, 0, len(raw)%aes.BlockSize)

	block, err := aes.NewCipher([]byte(chaoxingAESKey))
	require.NoError(t, err)
	plain := make([]byte, len(raw))
	cipher.NewCBCDecrypter(block, []byte(chaoxingAESKey)).CryptBlocks(plain, raw)

	padLen := int(plain[len(plain)-1])
	require.True(t, padLen > 0 && padLen <= aes.BlockSize)
	assert.Equal(t, "student-123", string(plain[:len(plain)-padLen]))
}

// TestPkcs7Pad 不足块长补满到块长，恰为块长整数倍时追加完整填充块。
func TestPkcs7Pad(t *testing.T) {
	padded := pkcs7Pad([]byte("abc"), 16)
	require.Len(t, padded, 16)
	require.Equal(t, byte(13), padded[15])

	exact := pkcs7Pad(make([]byte, 16), 16)
	require.Len(t, exact, 32)
	require.Equal(t, byte(16), exact[31])
}

// TestChaoxingLoginSuccess 登录发送加密表单并解析响应 cookies。
func TestChaoxingLoginSuccess(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/fanyalogin", r.URL.Path)
		require.NoError(t, r.ParseForm())
		require.NotEqual(t, "student", r.Form.Get("uname"))
		require.NotEqual(t, "secret", r.Form.Get("password"))
		require.Equal(t, "true", r.Form.Get("t"))
		require.Equal(t, "XMLHttpRequest", r.Header.Get("X-Requested-With"))
		http.SetCookie(w, &http.Cookie{Name: "cx_cookie", Value: "v1", Path: "/"})
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`{"status":true,"msg2":"ok","msg":"","url":"https://i.chaoxing.com"}`))
	}))
	t.Cleanup(srv.Close)
	c := newChaoxingClient(t, srv)

	cookies, err := c.Login(context.Background(), "student", "secret")

	require.NoError(t, err)
	assert.Equal(t, "v1", cookies["cx_cookie"])
}

// TestChaoxingLoginFailureMsg2 登录失败透传 msg2 错误消息。
func TestChaoxingLoginFailureMsg2(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`{"status":false,"msg2":"密码错误"}`))
	}))
	t.Cleanup(srv.Close)
	c := newChaoxingClient(t, srv)

	_, err := c.Login(context.Background(), "student", "wrong")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "学习通登录失败: 密码错误")
}

// TestChaoxingLoginFailureDefaultMessage 无错误消息时回退到默认文案。
func TestChaoxingLoginFailureDefaultMessage(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`{"status":false}`))
	}))
	t.Cleanup(srv.Close)
	c := newChaoxingClient(t, srv)

	_, err := c.Login(context.Background(), "student", "wrong")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "账号或密码错误")
}

// TestChaoxingFetchAllCourses 发送课程列表表单请求并返回响应体。
func TestChaoxingFetchAllCourses(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/mooc-ans/visit/courselistdata", r.URL.Path)
		require.NoError(t, r.ParseForm())
		require.Equal(t, "1", r.Form.Get("courseType"))
		cookie, err := r.Cookie("cx_cookie")
		require.NoError(t, err)
		require.Equal(t, "v1", cookie.Value)
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html>courses</html>"))
	}))
	t.Cleanup(srv.Close)
	c := newChaoxingClient(t, srv)

	body, err := c.FetchAllCourses(context.Background(), map[string]string{"cx_cookie": "v1"})

	require.NoError(t, err)
	assert.Equal(t, "<html>courses</html>", string(body))
}

// TestChaoxingFetchAllCoursesNonOK 非 200 状态码返回错误。
func TestChaoxingFetchAllCoursesNonOK(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	t.Cleanup(srv.Close)
	c := newChaoxingClient(t, srv)

	_, err := c.FetchAllCourses(context.Background(), nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "状态码: 502")
}

// TestChaoxingFetchMyWork 获取作业列表原始 HTML。
func TestChaoxingFetchMyWork(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, "/mooc-ans/work/stu-work", r.URL.Path)
		cookie, err := r.Cookie("cx_cookie")
		require.NoError(t, err)
		require.Equal(t, "v1", cookie.Value)
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html>work</html>"))
	}))
	t.Cleanup(srv.Close)
	c := newChaoxingClient(t, srv)

	body, err := c.FetchMyWork(context.Background(), map[string]string{"cx_cookie": "v1"})

	require.NoError(t, err)
	assert.Equal(t, "<html>work</html>", string(body))
}

// TestChaoxingFetchCourseTasks 携带课程/班级/学习进度参数获取作业列表。
func TestChaoxingFetchCourseTasks(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/work/task-list", r.URL.Path)
		assert.Equal(t, "c1", r.URL.Query().Get("courseId"))
		assert.Equal(t, "cl1", r.URL.Query().Get("classId"))
		assert.Equal(t, "cpi-1", r.URL.Query().Get("cpi"))
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html>tasks</html>"))
	}))
	t.Cleanup(srv.Close)
	c := newChaoxingClient(t, srv)

	body, err := c.FetchCourseTasks(context.Background(), nil, "c1", "cl1", "cpi-1")

	require.NoError(t, err)
	assert.Equal(t, "<html>tasks</html>", string(body))
}

// TestChaoxingLoginRequestError 登录请求网络错误时上抛。
func TestChaoxingLoginRequestError(t *testing.T) {
	// 指向已关闭 server，触发连接错误
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	srv.Close()

	tr := testutil.NewRoutingTransport(t, srv)
	c := &ChaoxingClient{BaseClient: NewBaseClient(resty.New()), loginResty: resty.New().SetTransport(tr).SetTimeout(100 * time.Millisecond)}

	_, err := c.Login(context.Background(), "student", "secret")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "学习通登录请求失败")
}
