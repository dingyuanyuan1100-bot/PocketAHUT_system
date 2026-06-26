package common

import (
	"crypto/rand"
	"math/big"
)

// alnumCharset 包含大小写字母和数字的字符集，用于随机字符串生成
const alnumCharset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// GetRandomString 生成长度为 length 的随机字符串（加密安全）
func GetRandomString(length int) string {
	if length <= 0 {
		return ""
	}
	result := make([]byte, length)
	charsetLen := big.NewInt(int64(len(alnumCharset)))
	for i := range result {
		n, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			result[i] = 'a'
			continue
		}
		result[i] = alnumCharset[n.Int64()]
	}
	return string(result)
}

// StringPtr 返回字符串指针；空字符串返回 nil，用于表达可空业务字段。
func StringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// StringValue 返回字符串指针字符串字面值；nil返回""
func StringValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
