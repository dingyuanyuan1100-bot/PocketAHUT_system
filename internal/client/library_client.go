package client

import (
	"net/http"

	"github.com/domye/campus/pkg/httputil"
	"github.com/go-resty/resty/v2"
)

// libraryBaseURL 图书馆 API 基础地址
const libraryBaseURL = "http://libwx.ahut.edu.cn/m/weixin"

const libraryUserAgent = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Mobile Safari/537.36 MicroMessenger/8.0.38.2401(0x28002658)"

// NewLibraryClient 创建预配置的 resty.Client，由 library service 内部使用 URL 拼接。
func NewLibraryClient(transport *http.Transport, proxyURL string) *resty.Client {
	c := httputil.NewRestyClient(libraryBaseURL, transport, proxyURL, map[string]string{"User-Agent": libraryUserAgent})
	return c
}
