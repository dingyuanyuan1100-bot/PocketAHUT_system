package middleware

import (
	"strings"

	"github.com/domye/campus/config"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/response"
)

// AdminAuth 管理后台认证中间件
// 校验 Authorization: Bearer <admin_secret>，admin_secret 由 config.toml 配置
func AdminAuth() gin.HandlerFunc {
	secret := config.GetConfig().Auth.AdminSecret
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.FailUnauthorized(c, "未提供管理后台认证信息")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			response.FailUnauthorized(c, "认证格式错误，须为 Bearer <admin_secret>")
			c.Abort()
			return
		}

		if parts[1] != secret {
			response.FailUnauthorized(c, "管理后台认证密钥无效")
			c.Abort()
			return
		}

		c.Next()
	}
}
