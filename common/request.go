package common

import (
	"net/http"
)

// SetDefaultRequestHeaders 给http.Request统一设置默认请求头
// 包含：User-Agent、Authorization、Content-Type
func SetDormRequestHeaders(req *http.Request) {
	// 1. 设置微信浏览器 UA
	req.Header.Set("User-Agent", UA)

	// 2. 设置统一的认证
	req.Header.Set("Authorization", DormBasicAuth)

	// 3. 设置表单提交类型
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
}
