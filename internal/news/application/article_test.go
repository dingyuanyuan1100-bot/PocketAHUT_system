package application

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	newsdomain "github.com/domye/campus/internal/news/domain"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/require"
)

// fakeVpnProxy 测试用 VPN 代理 stub：可配置 ProxyRequest 返回值。
type fakeVpnProxy struct {
	body       []byte
	err        error
	proxyCalls atomic.Int64
}

// ProxyRequest 记录调用并返回预置 body/error。支持并发调用。
func (f *fakeVpnProxy) ProxyRequest(ctx context.Context, system, userID, method, path string, queryParams, formBody, headers map[string]string) ([]byte, error) {
	f.proxyCalls.Add(1)
	return f.body, f.err
}

// DownloadFile 图片转 base64 场景不应触发（测试正文不含 VPN 图片）。
func (f *fakeVpnProxy) DownloadFile(ctx context.Context, fileURL, userID string) ([]byte, error) {
	return nil, errors.New("测试中不应调用 DownloadFile")
}

// newNewsTestServer 构造模拟学校网站（HTTPS）的测试 server，用于硬编码 https 域名抓取。
func newNewsTestServer(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()
	srv := httptest.NewTLSServer(handler)
	t.Cleanup(srv.Close)
	return srv
}

// newRoutingTransport 构造将所有出站连接重定向到 srv 的 http.Transport。
// resty 请求仍按原 URL 发出，但实际连接落在测试 server 上；TLS 校验关闭。
// 支持并发调用：transport 可复用，测试结束时关闭空闲连接。
func newRoutingTransport(t *testing.T, srv *httptest.Server) *http.Transport {
	t.Helper()
	addr := srv.Listener.Addr().String()
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, addr)
		},
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	t.Cleanup(tr.CloseIdleConnections)
	return tr
}

// errRoundTripper 恒失败的上游传输，用于覆盖 resty 请求出错分支。
type errRoundTripper struct{}

// RoundTrip 直接返回连接错误，模拟上游不可达。
func (errRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("dial tcp: connection refused")
}

const (
	academicListHTML = `<div class="scienceYield"><ul><li><a href="../info/1001/10001.htm"><h3>学业通知标题</h3><span class="time">2026年1月5日</span><p>通知内容摘要</p></a></li></ul></div>`
	testArticleURL   = "https://jwc.ahut.edu.cn/new-article.jsp?id=10001"
	testArticleHTML  = `<html><head><title>文章标题</title></head><body><div id="vsb_content"><p>正文段落</p><img src="/img/a.png"><a href="/info/x.htm">链接</a></div></body></html>`
)

// TestGetNews_RealClientFetch 走真实 resty 抓取：httptest 模拟上游，验证解析与缓存回填。
func TestGetNews_RealClientFetch(t *testing.T) {
	srv := newNewsTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/index/xytz.htm", r.URL.Path)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(academicListHTML))
	}))
	client := resty.New().SetTransport(newRoutingTransport(t, srv)).SetTimeout(5 * time.Second)
	cache := &fakeNewsCache{hit: false}
	s := &Service{client: client, cacheRepo: cache}
	s.fetchNewsFn = s.fetchNews

	items, err := s.GetNews(context.Background(), NewsAcademic)

	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, "学业通知标题", items[0].Title)
	require.Equal(t, "2026-01-05", items[0].Date)
	require.Equal(t, "https://jwc.ahut.edu.cn/info/1001/10001.htm", items[0].Url)
	require.Equal(t, int64(1), cache.setCalls.Load(), "抓取成功后应回填缓存")
}

// TestGetAllNews_SortByDateDesc 验证多类别合并后按日期降序排列。
func TestGetAllNews_SortByDateDesc(t *testing.T) {
	cache := &fakeNewsCache{hit: false}
	svc := newTestNewsService(cache, func(ctx context.Context, newsType NewsType) ([]NewsItem, error) {
		switch newsType {
		case NewsAcademic:
			return []NewsItem{{Title: "academic", Date: "2026-01-01"}}, nil
		case NewsAnnouncement:
			return []NewsItem{{Title: "announce", Date: "2026-03-01"}}, nil
		default: // NewsSchool
			return []NewsItem{{Title: "school", Date: "2026-02-01"}}, nil
		}
	})

	all, err := svc.GetAllNews(context.Background())

	require.NoError(t, err)
	require.Equal(t, []string{"announce", "school", "academic"},
		[]string{all[0].Title, all[1].Title, all[2].Title})
}

// TestGetAllNews_PartialFailure 验证单类别失败不阻塞其它类别（返回成功类别）。
func TestGetAllNews_PartialFailure(t *testing.T) {
	cache := &fakeNewsCache{hit: false}
	svc := newTestNewsService(cache, func(ctx context.Context, newsType NewsType) ([]NewsItem, error) {
		if newsType == NewsSchool {
			return nil, errCacheMiss
		}
		return []NewsItem{{Title: string(newsType), Date: "2026-01-01"}}, nil
	})

	all, err := svc.GetAllNews(context.Background())

	require.NoError(t, err)
	require.Len(t, all, 2, "失败的类别不应阻塞其它类别")
}

// TestGetAllNews_AllFail 验证全部类别失败时返回合并错误。
func TestGetAllNews_AllFail(t *testing.T) {
	cache := &fakeNewsCache{hit: false}
	svc := newTestNewsService(cache, func(ctx context.Context, newsType NewsType) ([]NewsItem, error) {
		return nil, errCacheMiss
	})

	all, err := svc.GetAllNews(context.Background())

	require.Error(t, err)
	require.Nil(t, all)
}

// TestGetArticleContent_Direct 直连获取文章正文，验证图片/链接补全为绝对路径。
func TestGetArticleContent_Direct(t *testing.T) {
	srv := newNewsTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(testArticleHTML))
	}))
	client := resty.New().SetTransport(newRoutingTransport(t, srv)).SetTimeout(5 * time.Second)
	s := &Service{client: client, cacheRepo: &fakeNewsCache{}}

	content, err := s.GetArticleContent(context.Background(), testArticleURL, "")

	require.NoError(t, err)
	require.Equal(t, "文章标题", content.Title)
	require.Contains(t, content.Content, "正文段落")
	require.Contains(t, content.Content, "https://jwc.ahut.edu.cn/img/a.png")
	require.Contains(t, content.Content, "https://jwc.ahut.edu.cn/info/x.htm")
}

// TestGetArticleContent_DirectError 直连上游失败时错误向上返回。
func TestGetArticleContent_DirectError(t *testing.T) {
	client := resty.New().SetTransport(errRoundTripper{}).SetTimeout(5 * time.Second)
	s := &Service{client: client, cacheRepo: &fakeNewsCache{}}

	_, err := s.GetArticleContent(context.Background(), testArticleURL, "")

	require.Error(t, err)
}

// TestGetArticleContent_ViaVPN 已绑定 VPN 的 jwc 文章走代理获取。
func TestGetArticleContent_ViaVPN(t *testing.T) {
	vpn := &fakeVpnProxy{body: []byte(testArticleHTML)}
	s := &Service{cacheRepo: &fakeNewsCache{}, vpnClient: vpn}

	content, err := s.GetArticleContent(context.Background(), testArticleURL, "20260001")

	require.NoError(t, err)
	require.Equal(t, "文章标题", content.Title)
	require.Contains(t, content.Content, "正文段落")
	require.Equal(t, int64(1), vpn.proxyCalls.Load())
}

// TestGetArticleContent_VPNFailFallbackDirect VPN 获取失败时回退直连并成功返回。
func TestGetArticleContent_VPNFailFallbackDirect(t *testing.T) {
	srv := newNewsTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(testArticleHTML))
	}))
	client := resty.New().SetTransport(newRoutingTransport(t, srv)).SetTimeout(5 * time.Second)
	s := &Service{
		client:    client,
		cacheRepo: &fakeNewsCache{},
		vpnClient: &fakeVpnProxy{err: errors.New("vpn down")},
	}

	content, err := s.GetArticleContent(context.Background(), testArticleURL, "20260001")

	require.NoError(t, err)
	require.Equal(t, "文章标题", content.Title)
}

// TestGetArticleContent_CacheHit 文章缓存命中时不触发任何上游请求（client 为 nil，若误触发将 panic）。
func TestGetArticleContent_CacheHit(t *testing.T) {
	cache := &fakeNewsCache{articleHit: true, article: newsdomain.ArticleContent{Title: "缓存标题", Content: "<p>缓存正文</p>"}}
	s := &Service{cacheRepo: cache}

	content, err := s.GetArticleContent(context.Background(), testArticleURL, "")

	require.NoError(t, err)
	require.Equal(t, "缓存标题", content.Title)
	require.Equal(t, "<p>缓存正文</p>", content.Content)
}
