// Package crypto 提供 AES-256-GCM 加密/解密功能。
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"io"
)

// EncryptSecret 使用 AES-256-GCM 加密数据
// 返回 base64(nonce + ciphertext)
func EncryptSecret(plaintext string, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptSecret 使用 AES-256-GCM 解密数据
// 输入为 base64(nonce + ciphertext)，若解密失败则原样返回（兼容已有明文数据）
func DecryptSecret(encrypted string, key []byte) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		// 非 base64 编码，视为未加密的明文（兼容迁移期）
		return encrypted, nil
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		// 太短，不是有效的密文，视为明文（兼容迁移期）
		return encrypted, nil
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		// GCM 认证失败，视为未加密的明文（兼容迁移期）
		return encrypted, nil
	}

	return string(plaintext), nil
}

// DeriveKey 将任意密码短语派生为 32 字节 AES-256 密钥
// 使用 SHA-256，保证任何长度的输入都得到固定 32 字节输出
func DeriveKey(passphrase string) []byte {
	hash := sha256.Sum256([]byte(passphrase))
	return hash[:]
}
