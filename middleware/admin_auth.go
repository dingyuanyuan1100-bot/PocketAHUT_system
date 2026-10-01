package middleware

import (
	"crypto/subtle"

	"github.com/domye/campus/config"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// AdminAuth 管理后台认证中间件
// 校验 Authorization: Bearer <admin_secret>，admin_secret 由 config.toml 配置
func AdminAuth() gin.HandlerFunc {
	secret := config.GetConfig().Auth.AdminSecret
	return func(c *gin.Context) {
		token, _ := parseBearerToken(c)
		if token == "" {
			response.FailUnauthorized(c, "未提供管理后台认证信息")
			c.Abort()
			return
		}

		if subtle.ConstantTimeCompare([]byte(token), []byte(secret)) != 1 {
			response.FailUnauthorized(c, "管理后台认证密钥无效")
			c.Abort()
			return
		}

		c.Next()
	}
}
