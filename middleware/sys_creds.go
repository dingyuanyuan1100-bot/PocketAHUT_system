package middleware

import (
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/pkg/constants"
	"github.com/gin-gonic/gin"
)

// SystemCredsHeader 前端设备发送子系统凭证的请求头。
const SystemCredsHeader = "X-System-Creds"

// SystemCredsMiddleware 从请求头提取子系统凭证并注入 request context。
// 各业务层通过 credential 包的 Require / AccountPassword / SystemCredsFromContext
// 按需读取。凭证缺失或解析失败时静默放行，由业务层决定报未绑定还是走缓存。
// 送达的 sysCodes 写入 context，供 response.Success 回吐给前端（避免重复发送）。
func SystemCredsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader(SystemCredsHeader)
		var sentCodes []string
		if header != "" {
			credsMap := credential.ParseSystemCredsHeader(header)
			if credsMap != nil {
				ctx := credential.WithSystemCredsMap(c.Request.Context(), credsMap)
				c.Request = c.Request.WithContext(ctx)
				sentCodes = make([]string, 0, len(credsMap))
				for sysCode := range credsMap {
					sentCodes = append(sentCodes, sysCode)
				}
			}
		}
		if len(sentCodes) > 0 {
			c.Set(string(constants.ContextKeySentSysCodes), sentCodes)
		}
		c.Next()
	}
}
