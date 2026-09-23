package middleware

import (
	"encoding/json"
	"strings"

	"github.com/domye/campus/internal/credential"
	cryptoUtil "github.com/domye/campus/pkg/crypto"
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
			credsMap := tryDecryptOrParse(header)
			if credsMap != nil {
				ctx := credential.WithSystemCredsMap(c.Request.Context(), credsMap)
				c.Request = c.Request.WithContext(ctx)
			}
		}
		c.Next()
	}
}

// tryDecryptOrParse 解析前端传来的凭证。
// 前端传递格式: {sysCode: "RSA密文", ...}
// 后端逐字段 RSA 解密，得到明文凭证。
func tryDecryptOrParse(header string) credential.SystemCredsMap {
	// 1. 解析 JSON
	var ciphertextMap map[string]string
	if err := json.Unmarshal([]byte(header), &ciphertextMap); err != nil {
		// 尝试旧格式（整个header是RSA密文）
		plaintext, err := cryptoUtil.GetKeyPair().Decrypt(header)
		if err != nil {
			return nil
		}
		return parseCredsJSON(plaintext)
	}

	// 2. 逐字段解密
	result := make(credential.SystemCredsMap)
	kp := cryptoUtil.GetKeyPair()
	for sysCode, ciphertext := range ciphertextMap {
		plaintext, err := kp.Decrypt(ciphertext)
		if err != nil {
			// 单个子系统解密失败，跳过
			continue
		}
		var creds credential.SystemCreds
		if err := json.Unmarshal([]byte(plaintext), &creds); err != nil {
			continue
		}
		if creds.Account == "" || creds.Password == "" {
			continue
		}
		result[sysCode] = &creds
	}

	if len(result) == 0 {
		return nil
	}
	return result
}

// parseCredsJSON 从明文 JSON 解析凭证映射（兼容旧格式）。
func parseCredsJSON(raw string) credential.SystemCredsMap {
	var credsMap credential.SystemCredsMap
	if err := json.Unmarshal([]byte(raw), &credsMap); err != nil {
		return nil
	}
	return filterCreds(credsMap)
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


