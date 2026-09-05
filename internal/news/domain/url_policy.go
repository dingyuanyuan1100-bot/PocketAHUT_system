package domain

import (
	"fmt"
	"net/url"
	"strings"
)

var allowedArticleHosts = map[string]struct{}{
	"jwc.ahut.edu.cn":  {},
	"news.ahut.edu.cn": {},
}

// ParseAllowedArticleURL parses an externally supplied news article URL and
// enforces the exact origins the backend is allowed to fetch. This is a
// security boundary: article URLs are accepted from authenticated clients and
// therefore must never become a generic server-side URL fetch primitive.
func ParseAllowedArticleURL(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("文章URL不能为空")
	}

	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return nil, fmt.Errorf("文章URL格式无效: %w", err)
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return nil, fmt.Errorf("文章URL仅允许HTTPS")
	}
	if u.User != nil {
		return nil, fmt.Errorf("文章URL不允许包含userinfo")
	}

	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if _, ok := allowedArticleHosts[host]; !ok {
		return nil, fmt.Errorf("文章URL域名不受信任")
	}
	if port := u.Port(); port != "" && port != "443" {
		return nil, fmt.Errorf("文章URL端口不受信任")
	}

	return u, nil
}
