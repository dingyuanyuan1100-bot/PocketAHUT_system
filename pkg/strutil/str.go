package strutil

import (
	"crypto/rand"
	"strings"
)

// alnumCharset 随机字符串的字符集：大小写字母与数字（不含 - _ ，避免与用户名后缀分隔符混淆）。
const alnumCharset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// GetRandomString 生成长度为 length 的随机字符串（字符集 [a-zA-Z0-9]）。
//
// 用途是非密钥标识：request_id 尾数、微信用户名后缀。密钥材料请直接用 crypto/rand。
// 取模存在可忽略的分布偏差（256%62），此处只要求不可预测、不要求均匀；
// 换取的是不再需要位掩码 + 拒绝采样的取样循环。
func GetRandomString(length int) string {
	if length <= 0 {
		return ""
	}
	buf := make([]byte, length)
	// Go 1.24 起 crypto/rand.Read 保证填满且永不返回错误。
	_, _ = rand.Read(buf)
	for i, b := range buf {
		buf[i] = alnumCharset[int(b)%len(alnumCharset)]
	}
	return string(buf)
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

// Build 拼接字符串片段，替代 strings.Builder 样板。
// separator 直接作为 parts 的一个元素传入即可，例如 Build(a, "/", b)。
func Build(parts ...string) string {
	// ponytail: 先算总长一次 Grow，再逐段 WriteString，最终一次 string() 转换。
	// 对比 fmt.Sprintf 省去 reflect 分配；对比手写 Builder 省去 10 行样板。
	total := 0
	for _, p := range parts {
		total += len(p)
	}
	var b strings.Builder
	b.Grow(total)
	for _, p := range parts {
		b.WriteString(p)
	}
	return b.String()
}
