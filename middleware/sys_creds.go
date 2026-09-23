package middleware

import (
	"github.com/domye/campus/internal/credential"
	"github.com/gin-gonic/gin"
)

// SystemCredsHeader 前端设备发送子系统凭证的请求头。
const SystemCredsHeader = "X-System-Creds"

// SystemCredsMiddleware 从请求头提取子系统凭证并注入 request context。
// 各业务层通过 credential.SystemCredsFromContext(ctx, sysCode) 按需读取。
// 凭证缺失或解析失败时静默放行（回退到 DB 或报未绑定）。
func SystemCredsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader(SystemCredsHeader)
		if header != "" {
			credsMap := credential.ParseSystemCredsHeader(header)
			if credsMap != nil {
				ctx := credential.WithSystemCredsMap(c.Request.Context(), credsMap)
				c.Request = c.Request.WithContext(ctx)
			}
		}
		c.Next()
	}
}
