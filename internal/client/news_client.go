package client

import (
	"net/http"

	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/httputil"
	"github.com/go-resty/resty/v2"
)

// NewNewsClient 创建预配置的 resty.Client，供新闻抓取使用（共享 transport 连接池）。
func NewNewsClient(transport *http.Transport, proxyURL string) *resty.Client {
	return httputil.NewRestyClient("", transport, proxyURL, map[string]string{
		"User-Agent": constants.UA,
	})
}
