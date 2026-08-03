package parser

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// 包级编译正则，避免每次调用重复编译
var (
	// loginErrJSRe 提取 CAS 登录页 script 中的 JS 错误数组（errors = ["..."]）。
	loginErrJSRe = regexp.MustCompile(`errors\s*=\s*\["([^"]+)"\]`)
)

// loginErrorHTMLSelectors 登录错误消息的 HTML 元素选择器，按优先级排序。
var loginErrorHTMLSelectors = []string{".errors", "#errormsg", "#msg", "b"}

// loginErrorKeywords b 标签提取错误消息时需命中的关键词，避免误报普通加粗文本。
var loginErrorKeywords = []string{"账号", "密码", "验证码", "错误", "失败"}

// HasVpnTicket 检查 cookies 中是否包含有效的 VPN ticket
func HasVpnTicket(cookies map[string]string) bool {
	for name := range cookies {
		if strings.Contains(name, "wengine_vpn_ticket") {
			return true
		}
	}
	return false
}

// IsVpnLoginPage 检查响应是否为 VPN 登录页
func IsVpnLoginPage(body []byte) bool {
	// 使用 bytes.Contains 避免多次 string() 拷贝（代理请求热路径）
	return bytes.Contains(body, []byte(`name="execution"`)) &&
		bytes.Contains(body, []byte(`name="username"`)) &&
		bytes.Contains(body, []byte(`name="password"`))
}

// ParseCookieSyncResponse 解析 Cookie 同步响应 "JSESSIONID=xxx; SERVERID_jwxt=xxx"
func ParseCookieSyncResponse(raw []byte) map[string]string {
	result := make(map[string]string)
	if len(raw) == 0 {
		return result
	}
	for _, part := range strings.Split(string(raw), ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			result[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
		}
	}
	return result
}

// ParseExecutionToken 从 CAS 登录页提取 execution 隐藏域值。
func ParseExecutionToken(body []byte) (string, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("解析登录页失败: %w", err)
	}
	execution, ok := doc.Find(`input[name="execution"]`).Attr("value")
	if !ok || execution == "" {
		return "", errors.New("无法从登录页提取 execution token")
	}
	return execution, nil
}

// ParseLoginError 从登录失败响应中提取错误消息，取不到返回空串。
func ParseLoginError(body []byte) string {
	// 1) JavaScript errors 数组（CAS 实际格式）：errors = ["..."]；JS 赋值非 HTML 结构，保留正则
	if matches := loginErrJSRe.FindStringSubmatch(string(body)); len(matches) >= 2 {
		if msg := strings.TrimSpace(matches[1]); msg != "" {
			return msg
		}
	}

	// 2) HTML 元素格式（保留向后兼容），按选择器优先级逐个查找
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return ""
	}
	for _, selector := range loginErrorHTMLSelectors {
		var msg string
		doc.Find(selector).Each(func(_ int, sel *goquery.Selection) {
			if msg != "" {
				return
			}
			text := strings.TrimSpace(sel.Text())
			if text == "" {
				return
			}
			// b 标签需命中错误关键词，避免误报普通加粗文本
			if goquery.NodeName(sel) == "b" && !containsLoginErrorKeyword(text) {
				return
			}
			msg = text
		})
		if msg != "" {
			return msg
		}
	}
	return ""
}

// containsLoginErrorKeyword 判断文本是否命中登录错误关键词
func containsLoginErrorKeyword(text string) bool {
	for _, kw := range loginErrorKeywords {
		if strings.Contains(text, kw) {
			return true
		}
	}
	return false
}

// IsCaptchaVisible 检查登录页面中验证码区域是否可见（非 display:none）
func IsCaptchaVisible(body []byte) bool {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return false
	}
	if doc.Find(`input[name="captcha"]`).Length() == 0 {
		return false
	}
	captchaDiv := doc.Find(`#captchaDiv`)
	if captchaDiv.Length() == 0 {
		return false
	}
	// 区域内必须有验证码图片源且未被隐藏
	if captchaDiv.Find(`[src]`).Length() == 0 {
		return false
	}
	return !strings.Contains(captchaDiv.AttrOr("style", ""), "display: none") &&
		!strings.Contains(captchaDiv.Text(), "display: none")
}

// CookieMap 将 cookie 列表转为 name→value 映射
func CookieMap(cookies []*http.Cookie) map[string]string {
	m := make(map[string]string, len(cookies))
	for _, c := range cookies {
		m[c.Name] = c.Value
	}
	return m
}
