package credential

import (
	"encoding/json"
	"fmt"

	cryptoUtil "github.com/domye/campus/pkg/crypto"
	"github.com/domye/campus/pkg/logger"
)

// ParseSystemCredsHeader 解析前端传来的凭证 header（逐字段 RSA 加密）。
// 前端传递格式: {sysCode: "RSA密文", ...}
// 后端逐字段 RSA 解密，得到明文凭证。
func ParseSystemCredsHeader(header string) SystemCredsMap {
	var ciphertextMap map[string]string
	if err := json.Unmarshal([]byte(header), &ciphertextMap); err != nil {
		return nil
	}
	return decryptCredsMap(ciphertextMap)
}

// DecryptPayload 解密前端绑定接口传输的加密凭证。
// payload 是 RSA 加密的 JSON 字符串，包含 {account, password}。
func DecryptPayload(payload string) (account, password string, err error) {
	var creds SystemCreds
	plaintext, err := cryptoUtil.GetKeyPair().Decrypt(payload)
	if err != nil {
		return "", "", err
	}
	if err := json.Unmarshal([]byte(plaintext), &creds); err != nil {
		return "", "", err
	}
	return creds.Account, creds.Password, nil
}

// decryptCredsMap 逐字段解密凭证 map。
func decryptCredsMap(ciphertextMap map[string]string) SystemCredsMap {
	result := make(SystemCredsMap)
	kp := cryptoUtil.GetKeyPair()

	for sysCode, ciphertext := range ciphertextMap {
		plaintext, err := kp.Decrypt(ciphertext)
		if err != nil {
			logger.SysError(fmt.Sprintf("凭证解密失败[%s]: %v", sysCode, err))
			continue
		}
		var creds SystemCreds
		if err := json.Unmarshal([]byte(plaintext), &creds); err != nil {
			logger.SysError(fmt.Sprintf("凭证解析失败[%s]: %v", sysCode, err))
			continue
		}
		if creds.Account == "" || creds.Password == "" {
			logger.SysError(fmt.Sprintf("凭证字段缺失[%s]: account=%q", sysCode, creds.Account))
			continue
		}
		result[sysCode] = &creds
	}

	if len(result) == 0 {
		return nil
	}
	return result
}
