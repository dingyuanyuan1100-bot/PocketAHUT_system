package middleware

import (
	"strconv"
	"strings"

	"github.com/domye/campus/config"
	"github.com/domye/campus/pkg/jwt"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/response"
)

const (
	// ContextKeyUserID 用户ID上下文键
	ContextKeyUserID = "user_id"
	// ContextKeyUsername 用户名上下文键
	ContextKeyUsername = "username"
)

// Auth JWT 认证中间件
// Auth JWT 认证中间件。
// 返回的 HandlerFunc 闭包捕获了 jwtSecret，避免每次请求都调用 config.GetConfig。
func Auth() gin.HandlerFunc {
	jwtSecret := config.GetConfig().Auth.JWTSecret
	return func(c *gin.Context) {
		// 从 Header 获取 token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.FailUnauthorized(c, "未登录或登录已过期")
			c.Abort()
			return
		}

		// 解析 Bearer token
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			response.FailUnauthorized(c, "请求头中 auth 格式错误")
			c.Abort()
			return
		}

		// 解析 token
		claims, err := jwt.ParseToken(parts[1], jwtSecret)
		if err != nil {
			response.FailUnauthorized(c, "token 无效或已过期")
			c.Abort()
			return
		}

		// 将用户信息存入上下文
		c.Set(ContextKeyUserID, claims.UserID)
		c.Set(ContextKeyUsername, claims.Username)

		c.Next()
	}
}

// GetUserID 从上下文获取用户 ID
func GetUserID(c *gin.Context) string {
	if userID, exists := c.Get(ContextKeyUserID); exists {
		return userID.(string)
	}
	return ""
}

// GetUserIDInt 从上下文获取用户 ID 并转为 int
// 调用方需确保 userID 已通过 Auth 中间件验证
func GetUserIDInt(c *gin.Context) (int, error) {
	id := GetUserID(c)
	if id == "" {
		return 0, nil
	}
	return strconv.Atoi(id)
}
