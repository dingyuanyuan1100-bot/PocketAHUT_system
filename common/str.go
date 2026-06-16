package common

import (
	"crypto/rand"
	"math/big"
)

const alphanumericCharset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func GetRandomString(length int) string {
	if length <= 0 {
		return ""
	}
	result := make([]byte, length)
	charsetLen := big.NewInt(int64(len(alphanumericCharset)))
	for i := range result {
		n, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			// 加密随机数生成失败（极端情况），回退到简单字符
			result[i] = 'a'
			continue
		}
		result[i] = alphanumericCharset[n.Int64()]
	}
	return string(result)
}
