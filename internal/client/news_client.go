package client

import (
	"fmt"
	"net/http"

	newsdomain "github.com/domye/campus/internal/news/domain"
	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/httputil"
	"github.com/go-resty/resty/v2"
)

// NewNewsClient 创建预配置的 resty.Client，供新闻抓取使用（共享 transport 连接池）。
func NewNewsClient(transport *http.Transport, proxyURL string) *resty.Client {
	client := httputil.NewRestyClient("", transport, proxyURL, map[string]string{
		"User-Agent": constants.UA,
	})
	client.SetRedirectPolicy(
		resty.FlexibleRedirectPolicy(5),
		resty.RedirectPolicyFunc(func(req *http.Request, _ []*http.Request) error {
			if _, err := newsdomain.ParseAllowedArticleURL(req.URL.String()); err != nil {
				return fmt.Errorf("拒绝不受信任的新闻重定向: %w", err)
			}
			return nil
		}),
	)
	return client
}
