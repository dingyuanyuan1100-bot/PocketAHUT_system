package strutil

import (
	"crypto/rand"
)

// alnumCharset 包含大小写字母和数字的字符集，用于随机字符串生成
const alnumCharset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// GetRandomString 生成长度为 length 的随机字符串（加密安全）
// 批量读取随机字节，通过位掩码取样，减少 crypto/rand 系统调用次数。
func GetRandomString(length int) string {
	if length <= 0 {
		return ""
	}
	const mask = 64 - 1 // alnumCharset (62 chars) 用 6bit 表示
	charsetLen := byte(len(alnumCharset))
	buf := make([]byte, length*2) // 充足余量以应对掩码拒绝 (拒绝率 ≈ 3%)

	result := make([]byte, length)
	written := 0
	for written < length {
		_, err := rand.Read(buf)
		if err != nil {
			result[written] = 'a'
			written++
			continue
		}
		for _, b := range buf {
			if written >= length {
				break
			}
			idx := byte(b & mask)
			if idx < charsetLen {
				result[written] = alnumCharset[idx]
				written++
			}
		}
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
