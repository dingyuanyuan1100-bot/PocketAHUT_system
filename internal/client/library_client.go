package client

import (
	"net/http"

	"github.com/domye/campus/pkg/httputil"
	"github.com/go-resty/resty/v2"
)

// LibraryBaseURL 图书馆 API 基础地址
const LibraryBaseURL = "http://libwx.ahut.edu.cn/m/weixin"

const libraryUserAgent = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Mobile Safari/537.36 MicroMessenger/8.0.38.2401(0x28002658)"

// NewLibraryClient 创建预配置的 resty.Client，由 library service 内部使用 URL 拼接。
func NewLibraryClient(transport *http.Transport, proxyURL string) *resty.Client {
	c := resty.New().
		SetBaseURL(LibraryBaseURL).
		SetTimeout(httputil.DefaultHTTPTimeout).
		SetTransport(transport).
		SetHeaders(map[string]string{"User-Agent": libraryUserAgent})
	httputil.SetProxyFromEnv(c, proxyURL)
	return c
}
