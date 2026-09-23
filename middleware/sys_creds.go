package middleware

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"sync"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/credential"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/pbkdf2"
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
			credsMap := tryDecryptOrParse(header, c.GetHeader("Authorization"))
			if credsMap != nil {
				ctx := credential.WithSystemCredsMap(c.Request.Context(), credsMap)
				c.Request = c.Request.WithContext(ctx)
			}
		}
		c.Next()
	}
}

// tryDecryptOrParse 尝试解密（加密传输）或直接 base64 解码（明文传输）。
func tryDecryptOrParse(header, authHeader string) credential.SystemCredsMap {
	if token := extractBearerToken(authHeader); token != "" {
		plaintext, err := decryptPayload(header, token)
		if err != nil {
			return nil // 解密失败，不 fallback 到明文
		}
		return parseCredsJSON(plaintext)
	}
	return parseSystemCreds(header)
}

// parseCredsJSON 从明文 JSON 解析凭证映射。
func parseCredsJSON(raw string) credential.SystemCredsMap {
	var credsMap credential.SystemCredsMap
	if err := json.Unmarshal([]byte(raw), &credsMap); err != nil {
		return nil
	}
	return filterCreds(credsMap)
}

// parseSystemCreds 从 base64(JSON) 解析凭证映射（兼容旧明文传输）。
func parseSystemCreds(header string) credential.SystemCredsMap {
	raw, err := base64.StdEncoding.DecodeString(header)
	if err != nil {
		return nil
	}
	return parseCredsJSON(string(raw))
}

// filterCreds 过滤空凭证，全空时返回 nil。
func filterCreds(credsMap credential.SystemCredsMap) credential.SystemCredsMap {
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

// ==================== 传输加密解密 ====================

var transportKeyCache sync.Map

func deriveTransportKey(token string) []byte {
	salt := config.GetConfig().Auth.CredsEncryptionKey
	cacheKey := token + ":" + salt
	if cached, ok := transportKeyCache.Load(cacheKey); ok {
		return cached.([]byte)
	}
	key := pbkdf2.Key([]byte(token), []byte(salt), 100000, 32, sha256.New)
	transportKeyCache.Store(cacheKey, key)
	return key
}

func decryptPayload(header, accessToken string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(header)
	if err != nil {
		return "", err
	}
	if len(data) < 12 {
		return "", errors.New("ciphertext too short")
	}
	iv := data[:12]
	ciphertext := data[12:]

	key := deriveTransportKey(accessToken)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	plaintext, err := gcm.Open(nil, iv, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

func extractBearerToken(authHeader string) string {
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(authHeader, "Bearer ")
}
