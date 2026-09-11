package application

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/domye/campus/internal/testutil"
	"github.com/domye/campus/pkg/apperror"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/require"
)

// newLibraryTestServer 构造模拟图书馆微信 API 的测试 server（基础地址为 http 硬编码域名）。
func newLibraryTestServer(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv
}

const (
	searchHTML = `<div class="weui_panel_hd">共2条结果</div>
<a class="weui_media_box weui_media_appmsg" href="/m/weixin/wdetail.action?id=1001">
  <div class="weui_media_title">Go语言程序设计</div>
  <div class="weui_media_desc">I247.5 余华 / 作家出版社 / 1998</div>
  <div class="weui_media_info_meta">馆藏(5) / 可借(3)</div>
</a>`

	detailHTML = `<div class="weui_media_title">Go语言程序设计</div>
<div class="weui_media_desc"><a>张三</a><a>李四</a></div>
<div class="weui_media_info_meta">出版信息：机械工业出版社 / 2020</div>
<div class="weui_media_info_meta">ISBN：978-7-111-12345-6</div>
<div class="weui_panel">
  <div class="weui_panel_hd">馆藏信息</div>
  <div class="weui_media_box weui_media_appmsg">
    <div class="weui_media_title">TP312-1</div>
    <div class="weui_media_desc">三楼书库</div>
    <div class="weui_media_info_meta">馆藏(2) / 可借(2)</div>
  </div>
</div>`
)

// TestSearchBooks_Success 检索成功：验证请求参数与解析结果。
func TestSearchBooks_Success(t *testing.T) {
	srv := newLibraryTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/m/weixin"+searchURI, r.URL.Path)
		require.Equal(t, "go", r.URL.Query().Get("q"))
		require.Equal(t, "any", r.URL.Query().Get("t"))
		require.Equal(t, "2", r.URL.Query().Get("page"))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(searchHTML))
	}))
	svc := NewService(resty.New().SetBaseURL("http://libwx.ahut.edu.cn/m/weixin").SetTransport(testutil.NewRoutingTransport(t, srv)).SetTimeout(5 * time.Second))

	resp, err := svc.SearchBooks("go", 2)

	require.NoError(t, err)
	require.Equal(t, 2, resp.Total)
	require.Equal(t, 2, resp.Page)
	require.Len(t, resp.Results, 1)
	require.Equal(t, "1001", resp.Results[0].ID)
	require.Equal(t, "Go语言程序设计", resp.Results[0].Title)
	require.Equal(t, "I247.5", resp.Results[0].CallNo)
	require.Equal(t, "余华", resp.Results[0].Author)
	require.Equal(t, "1998", resp.Results[0].PubYear)
	require.Equal(t, 5, resp.Results[0].TotalCount)
	require.Equal(t, 3, resp.Results[0].AvailCount)
}

// TestSearchBooks_UpstreamError 上游请求失败时返回 UPSTREAM_ERROR。
func TestSearchBooks_UpstreamError(t *testing.T) {
	svc := NewService(resty.New().SetBaseURL("http://libwx.ahut.edu.cn/m/weixin").SetTransport(testutil.ErrRoundTripper{}).SetTimeout(5 * time.Second))

	_, err := svc.SearchBooks("go", 1)

	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// TestGetBookDetail_Success 图书详情成功：验证作者/出版信息/ISBN/馆藏解析。
func TestGetBookDetail_Success(t *testing.T) {
	srv := newLibraryTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/m/weixin"+detailURI, r.URL.Path)
		require.Equal(t, "1001", r.URL.Query().Get("id"))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(detailHTML))
	}))
	svc := NewService(resty.New().SetBaseURL("http://libwx.ahut.edu.cn/m/weixin").SetTransport(testutil.NewRoutingTransport(t, srv)).SetTimeout(5 * time.Second))

	detail, err := svc.GetBookDetail("1001")

	require.NoError(t, err)
	require.Equal(t, "1001", detail.ID)
	require.Equal(t, "Go语言程序设计", detail.Title)
	require.Equal(t, []string{"张三", "李四"}, detail.Authors)
	require.Equal(t, "机械工业出版社", detail.Publisher)
	require.Equal(t, "2020", detail.PubYear)
	require.Equal(t, "978-7-111-12345-6", detail.ISBN)
	require.Len(t, detail.Holdings, 1)
	require.Equal(t, "TP312-1", detail.Holdings[0].CallNo)
	require.Equal(t, 2, detail.Holdings[0].Total)
	require.Equal(t, 2, detail.Holdings[0].Available)
}

// TestGetBookDetail_UpstreamError 上游请求失败时返回 UPSTREAM_ERROR。
func TestGetBookDetail_UpstreamError(t *testing.T) {
	svc := NewService(resty.New().SetBaseURL("http://libwx.ahut.edu.cn/m/weixin").SetTransport(testutil.ErrRoundTripper{}).SetTimeout(5 * time.Second))

	_, err := svc.GetBookDetail("1001")

	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}
