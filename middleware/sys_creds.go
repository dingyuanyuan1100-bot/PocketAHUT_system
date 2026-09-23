package middleware

import (
	"encoding/base64"
	"encoding/json"

	"github.com/domye/campus/internal/credential"
	"github.com/gin-gonic/gin"
)

// SystemCredsHeader 前端设备发送子系统凭证的请求头。
// 值为 base64(JSON{sysCode: {account, password}})，一次携带所有本地凭证。
const SystemCredsHeader = "X-System-Creds"

// SystemCredsMiddleware 从请求头提取子系统凭证并注入 request context。
// 各业务层通过 credential.SystemCredsFromContext(ctx, sysCode) 按需读取。
// 凭证缺失或解析失败时静默放行（回退到 DB 或报未绑定）。
func SystemCredsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader(SystemCredsHeader)
		if header != "" {
			if credsMap := parseSystemCreds(header); credsMap != nil {
				ctx := credential.WithSystemCredsMap(c.Request.Context(), credsMap)
				c.Request = c.Request.WithContext(ctx)
			}
		}
		c.Next()
	}
}

func parseSystemCreds(header string) credential.SystemCredsMap {
	raw, err := base64.StdEncoding.DecodeString(header)
	if err != nil {
		return nil
	}
	var credsMap credential.SystemCredsMap
	if err := json.Unmarshal(raw, &credsMap); err != nil {
		return nil
	}
	// 过滤掉空凭证
	for k, v := range credsMap {
		if v.Account == "" || v.Password == "" {
			delete(credsMap, k)
		}
	}
	if len(credsMap) == 0 {
		return nil
	}
	return credsMap
}
