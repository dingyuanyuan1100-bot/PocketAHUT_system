package application

import (
	"fmt"
	"maps"

	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
)

// mergeCookieMaps 合并多个 cookie map（后者覆盖前者）
func mergeCookieMaps(srcMaps ...map[string]string) map[string]string {
	total := 0
	for _, m := range srcMaps {
		total += len(m)
	}
	r := make(map[string]string, total)
	for _, m := range srcMaps {
		maps.Copy(r, m)
	}
	return r
}

// buildCasLoginURL 构造 CAS 登录 URL（service 参数需先 url.QueryEscape）
func buildCasLoginURL(info vpncasDomain.VpnSystemInfo, service string) string {
	return fmt.Sprintf("%s/%s/%s%s?service=%s", vpncasDomain.VpnCasBaseURL, info.Protocol, info.Hash, vpncasDomain.SsoLoginPath, service)
}
