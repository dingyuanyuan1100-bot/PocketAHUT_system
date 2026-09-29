// Package password 提供密码哈希验证和消息摘要功能。
package password

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"

	"golang.org/x/crypto/bcrypt"
)

// HashPassword 对密码进行 bcrypt 加密
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword 验证密码是否与 bcrypt 哈希匹配
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// MD5Hash 计算 MD5 哈希值
func MD5Hash(text string) string {
	hash := md5.Sum([]byte(text))
	return hex.EncodeToString(hash[:])
}

// HashJSON 将任意参数序列化为 JSON 后取 MD5，用作缓存键后缀。
// 序列化失败（不可序列化类型）时按空 JSON 处理，与原各模块的 paramsHash 行为一致。
func HashJSON(params any) string {
	b, _ := json.Marshal(params)
	return MD5Hash(string(b))
}
