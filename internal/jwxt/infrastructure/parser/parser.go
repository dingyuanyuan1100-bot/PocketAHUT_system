package parser

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// getText 提取 goquery Selection 的纯文本并去除首尾空白
func getText(s *goquery.Selection) string {
	return strings.TrimSpace(s.Text())
}

// extractQueryParam 从 URL 中提取指定查询参数的值
func extractQueryParam(url, param string) string {
	prefix := param + "="
	idx := strings.Index(url, prefix)
	if idx == -1 {
		return ""
	}
	start := idx + len(prefix)
	end := strings.IndexAny(url[start:], "& \"'")
	if end == -1 {
		return url[start:]
	}
	return url[start : start+end]
}
