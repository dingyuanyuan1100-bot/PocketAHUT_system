package crypto

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"sync"
)

const rsaKeySize = 2048

// KeyPair RSA 密钥对。
type KeyPair struct {
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
}

var (
	keyPairOnce sync.Once
	keyPair     *KeyPair
)

// InitKeyPair 初始化全局 RSA 密钥对。
// productionKey 为 PEM 编码的私钥；传空则自动生成（开发环境）。
func InitKeyPair(productionKey string) {
	keyPairOnce.Do(func() {
		var priv *rsa.PrivateKey
		var err error

		if productionKey != "" {
			priv, err = parsePrivateKey(productionKey)
			if err != nil {
				panic("crypto: failed to parse RSA private key: " + err.Error())
			}
		} else {
			priv, err = rsa.GenerateKey(rand.Reader, rsaKeySize)
			if err != nil {
				panic("crypto: failed to generate RSA key pair: " + err.Error())
			}
		}
		keyPair = &KeyPair{privateKey: priv, publicKey: &priv.PublicKey}
	})
}

// GetKeyPair 获取全局 RSA 密钥对（必须先调用 InitKeyPair）。
func GetKeyPair() *KeyPair {
	if keyPair == nil {
		panic("crypto: KeyPair not initialized, call InitKeyPair first")
	}
	return keyPair
}

// PrivateKeyPEM 返回私钥的 PEM 编码（用于持久化/备份）。
func (kp *KeyPair) PrivateKeyPEM() string {
	der := x509.MarshalPKCS1PrivateKey(kp.privateKey)
	block := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: der,
	}
	return string(pem.EncodeToMemory(block))
}

// PublicKeyPEM 返回公钥的 PEM 编码（供前端使用）。
func (kp *KeyPair) PublicKeyPEM() string {
	der, err := x509.MarshalPKIXPublicKey(kp.publicKey)
	if err != nil {
		return ""
	}
	block := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: der,
	}
	return string(pem.EncodeToMemory(block))
}

// Encrypt 用公钥加密明文，返回 base64 编码的密文。
// 主要供测试使用（生产环境前端直接加密，后端只解密）。
func (kp *KeyPair) Encrypt(plaintext string) (string, error) {
	ciphertext, err := rsa.EncryptOAEP(
		sha256.New(),
		rand.Reader,
		kp.publicKey,
		[]byte(plaintext),
		nil,
	)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt 用私钥解密 base64 编码的密文。
func (kp *KeyPair) Decrypt(encodedCiphertext string) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(encodedCiphertext)
	if err != nil {
		return "", errors.New("invalid base64 ciphertext")
	}
	plaintext, err := rsa.DecryptOAEP(
		sha256.New(),
		rand.Reader,
		kp.privateKey,
		ciphertext,
		nil,
	)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

// parsePrivateKey 从 PEM 解析私钥。
func parsePrivateKey(pemStr string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, errors.New("invalid PEM block")
	}
	return x509.ParsePKCS1PrivateKey(block.Bytes)
}

// GenerateKeyPairPEM 生成新密钥对，返回 (privateKeyPEM, publicKeyPEM)。
// 用于首次部署时生成配置。
func GenerateKeyPairPEM() (string, string, error) {
	priv, err := rsa.GenerateKey(rand.Reader, rsaKeySize)
	if err != nil {
		return "", "", err
	}

	privDER := x509.MarshalPKCS1PrivateKey(priv)
	privPEM := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: privDER}))

	pubDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		return "", "", err
	}
	pubPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER}))

	return privPEM, pubPEM, nil
}
