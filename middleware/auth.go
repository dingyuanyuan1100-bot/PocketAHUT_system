package middleware

import (
	"strconv"
	"strings"

	"github.com/domye/campus/config"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/jwt"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

const (
	// ContextKeyUserID 用户ID上下文键
	ContextKeyUserID = "user_id"
	// ContextKeyUsername 用户名上下文键
	ContextKeyUsername = "username"
)

// parseBearerToken 解析 Authorization: Bearer <token>。
// 返回 token 与校验消息；errMsg 非空表示头缺失或格式非法（消息可直接作为响应提示）。
// 供 Auth / AdminAuth 复用，避免两处重复解析逻辑。
func parseBearerToken(c *gin.Context) (token, errMsg string) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return "", "未登录或登录已过期"
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
		return "", "请求头中 auth 格式错误"
	}
	return parts[1], ""
}

// Auth JWT 认证中间件。
// 返回的 HandlerFunc 闭包捕获了 jwtSecret，避免每次请求都调用 config.GetConfig。
func Auth() gin.HandlerFunc {
	jwtSecret := config.GetConfig().Auth.JWTSecret
	return func(c *gin.Context) {
		token, errMsg := parseBearerToken(c)
		if errMsg != "" {
			response.FailUnauthorized(c, errMsg)
			c.Abort()
			return
		}

		// 解析 token
		claims, err := jwt.ParseToken(token, jwtSecret)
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
	if v, exists := c.Get(ContextKeyUserID); exists {
		if userID, ok := v.(string); ok {
			return userID
		}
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

// MustGetUserID 从上下文获取用户 ID，失败时自动写入 401 响应。
// 返回 (userID, ok)；ok=false 表示已写响应，调用方应直接 return。
func MustGetUserID(c *gin.Context) (string, bool) {
	userID := GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return "", false
	}
	return userID, true
}

// MustGetUserIDInt 从上下文获取用户 ID 并转为 int，失败时自动写入错误响应。
// 返回 (userID, ok)；ok=false 表示已写响应，调用方应直接 return。
func MustGetUserIDInt(c *gin.Context) (int, bool) {
	userID := GetUserID(c)
	if userID == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidUserID, "用户ID格式错误"))
		return 0, false
	}
	id, err := strconv.Atoi(userID)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidUserID, "用户ID格式错误"))
		return 0, false
	}
	return id, true
}
