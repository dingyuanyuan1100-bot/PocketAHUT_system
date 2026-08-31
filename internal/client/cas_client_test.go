package client

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

// casTicketJWT 构造 payload 含 idToken 的 CAS ticket（JWT 三段式）。
func casTicketJWT(idToken string) string {
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"idToken":"` + idToken + `"}`))
	return "eyJhbGciOiJSUzUxMiJ9." + payload + ".sig"
}

// mockApereoCAS 模拟 Apereo CAS：GET 下发 JSESSIONID+execution，POST 必须携带 JSESSIONID 才签发 ticket。
func mockApereoCAS() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			http.SetCookie(w, &http.Cookie{Name: "JSESSIONID", Value: "abc123"})
			_, _ = w.Write([]byte(`<html><form><input name="execution" value="e1s2t3"/></form></html>`))
			return
		}
		if r.Method == http.MethodPost {
			if _, err := r.Cookie("JSESSIONID"); err != nil {
				// flow 未绑定会话：Apereo CAS 重新渲染登录页，不签发 ticket
				_, _ = w.Write([]byte(`<html><form><input name="execution" value="e1s2t3"/></form></html>`))
				return
			}
			w.Header().Set("Location", "https://superapp.paas.ahut.edu.cn/pages/tab/index/index?ticket="+casTicketJWT("idtok-1"))
			w.WriteHeader(http.StatusFound)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	}))
}

// TestCasClientLoginByCAS_RequiresSharedCookieJar 回归：CAS flow 要求 GET/POST 共享 JSESSIONID，
// 若客户端无 cookie jar，POST 不携带会话 cookie，CAS 拒绝签发 ticket（对应"获取idToken失败"）。
func TestCasClientLoginByCAS_RequiresSharedCookieJar(t *testing.T) {
	server := mockApereoCAS()
	defer server.Close()

	c := NewCasClient(http.DefaultTransport.(*http.Transport), server.URL+"/cas/login")
	token, err := c.LoginByCAS(context.Background(), "u", "p", "https://superapp.paas.ahut.edu.cn/pages/tab/index/index")

	require.NoError(t, err)
	require.Equal(t, "idtok-1", token)
}

// mockApereoCASConcurrent 模拟并发场景下的 Apereo CAS：
// 每个 GET 下发唯一会话 cookie 与绑定的 execution，POST 必须携带与 execution 匹配的会话 cookie 才签发 ticket。
func mockApereoCASConcurrent() *httptest.Server {
	var counter atomic.Int64
	var binding sync.Map // sid -> execution

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			n := counter.Add(1)
			sid := fmt.Sprintf("sid-%d", n)
			exec := fmt.Sprintf("e%d", n)
			binding.Store(sid, exec)
			http.SetCookie(w, &http.Cookie{Name: "JSESSIONID", Value: sid})
			_, _ = w.Write([]byte(`<html><form><input name="execution" value="` + exec + `"/></form></html>`))
			return
		}
		if r.Method == http.MethodPost {
			_ = r.ParseForm()
			exec := r.Form.Get("execution")
			ck, err := r.Cookie("JSESSIONID")
			if err != nil {
				_, _ = w.Write([]byte(`<html><form><input name="execution" value="e"/></form></html>`))
				return
			}
			if want, ok := binding.Load(ck.Value); !ok || want != exec {
				// 会话 cookie 与 execution 不匹配：并发登录互相覆盖了 cookie
				_, _ = w.Write([]byte(`<html><form><input name="execution" value="e"/></form></html>`))
				return
			}
			w.Header().Set("Location", "https://superapp.paas.ahut.edu.cn/pages/tab/index/index?ticket="+casTicketJWT("idtok-"+ck.Value))
			w.WriteHeader(http.StatusFound)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	}))
}

// TestCasClientLoginByCAS_ConcurrentIsolation 并发登录回归：每个登录 flow 使用独立会话 cookie，
// 并发登录互不污染 JSESSIONID；否则部分登录因 cookie 被覆盖而失败（"获取idToken失败"）。
func TestCasClientLoginByCAS_ConcurrentIsolation(t *testing.T) {
	server := mockApereoCASConcurrent()
	defer server.Close()

	c := NewCasClient(http.DefaultTransport.(*http.Transport), server.URL+"/cas/login")

	const workers, rounds = 16, 20
	for round := 0; round < rounds; round++ {
		var wg sync.WaitGroup
		errs := make([]error, workers)
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				_, errs[idx] = c.LoginByCAS(context.Background(), "u", "p", "https://superapp.paas.ahut.edu.cn/pages/tab/index/index")
			}(i)
		}
		wg.Wait()
		for i, err := range errs {
			if err != nil {
				t.Fatalf("round %d worker %d: 并发登录失败: %v", round, i, err)
			}
		}
	}
}
