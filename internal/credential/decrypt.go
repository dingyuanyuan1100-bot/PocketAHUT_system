package credential

import (
	"encoding/base64"
	"encoding/json"

	cryptoUtil "github.com/domye/campus/pkg/crypto"
)

// ParseSystemCredsHeader 解析前端传来的凭证 header。
// 前端传递格式: {sysCode: "RSA密文", ...}
// 后端逐字段 RSA 解密，得到明文凭证。
func ParseSystemCredsHeader(header string) SystemCredsMap {
	// 1. 尝试 JSON 格式（新格式：逐字段加密）
	var ciphertextMap map[string]string
	if err := json.Unmarshal([]byte(header), &ciphertextMap); err == nil {
		return decryptCredsMap(ciphertextMap)
	}

	// 2. 尝试旧格式 1：整个 header 是 RSA 密文
	plaintext, err := cryptoUtil.GetKeyPair().Decrypt(header)
	if err == nil {
		return parseCredsJSON(plaintext)
	}

	// 3. 尝试旧格式 2：base64 编码的明文 JSON
	if decoded, decErr := base64.StdEncoding.DecodeString(header); decErr == nil {
		if credsMap := parseCredsJSON(string(decoded)); credsMap != nil {
			return credsMap
		}
	}

	return nil
}

// decryptCredsMap 逐字段解密凭证 map。
func decryptCredsMap(ciphertextMap map[string]string) SystemCredsMap {
	result := make(SystemCredsMap)
	kp := cryptoUtil.GetKeyPair()

	for sysCode, ciphertext := range ciphertextMap {
		plaintext, err := kp.Decrypt(ciphertext)
		if err != nil {
			continue // 单个子系统解密失败，跳过
		}
		var creds SystemCreds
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
func parseCredsJSON(raw string) SystemCredsMap {
	var credsMap SystemCredsMap
	if err := json.Unmarshal([]byte(raw), &credsMap); err != nil {
		return nil
	}
	return filterCreds(credsMap)
}

// filterCreds 过滤空凭证，全空时返回 nil。
func filterCreds(credsMap SystemCredsMap) SystemCredsMap {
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
