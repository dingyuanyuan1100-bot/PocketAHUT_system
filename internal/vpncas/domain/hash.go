package domain

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"fmt"
	"sync"
)

// VPN Hash 算法
// 参考: https://github.com/lcandy2/webvpn-converter
// 算法: AES-128-CFB 加密内部域名
// 格式: hash = hex(iv) + hex(AES_CFB_encrypt(domain))[:domain.length*2]
const (
	vpnKeyHex = "77726476706e69737468656265737421" // key 的 hex 编码
	vpnKey    = "wrdvpnisthebest!"                 // 16 字节密钥
	vpnIv     = "wrdvpnisthebest!"                 // 16 字节初始向量
)

// hashCache 已计算过的域名 → hash 缓存，避免每次请求重复 AES 加密
var hashCache sync.Map

// DomainToVpnHash 内部域名 → VPN Hash
// 使用 AES-128-CFB 加密，兼容 webvpn-converter 项目；结果按域名缓存
func DomainToVpnHash(domain string) string {
	if cached, ok := hashCache.Load(domain); ok {
		return cached.(string)
	}
	hash := computeDomainHash(domain)
	hashCache.Store(domain, hash)
	return hash
}

func computeDomainHash(domain string) string {
	key := []byte(vpnKey)
	iv := []byte(vpnIv)

	block, err := aes.NewCipher(key)
	if err != nil {
		panic("vpn hash aes init failed: " + err.Error())
	}

	// AES-128-CFB 加密（Wengine VPN 标准，必须用 CFB 以兼容）
	//nolint:staticcheck
	stream := cipher.NewCFBEncrypter(block, iv)
	plaintext := rightPad([]byte(domain), 16)
	ciphertext := make([]byte, len(plaintext))
	stream.XORKeyStream(ciphertext, plaintext)

	// 输出: hex(iv) + hex(ciphertext)[:domain.length*2]
	ivHex := hex.EncodeToString(iv)
	cipherHex := hex.EncodeToString(ciphertext)[:len(domain)*2]

	return ivHex + cipherHex
}

// VpnHashToDomain VPN Hash → 内部域名
func VpnHashToDomain(hash string) (string, error) {
	ivHexLen := len(vpnKeyHex)
	if len(hash) <= ivHexLen {
		return "", fmt.Errorf("hash 长度不足: %d", len(hash))
	}

	key := []byte(vpnKey)
	iv := []byte(vpnIv)
	cipherHex := hash[ivHexLen:]
	domainLen := len(cipherHex) / 2

	// 补齐到 16 字节倍数
	paddedHex := rightPad(cipherHex, 32)
	ciphertext, err := hex.DecodeString(paddedHex)
	if err != nil {
		return "", fmt.Errorf("hash hex 解码失败: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("aes 初始化失败: %w", err)
	}

	// AES-128-CFB 解密（Wengine VPN 标准，必须用 CFB 以兼容）
	//nolint:staticcheck
	stream := cipher.NewCFBDecrypter(block, iv)
	plaintext := make([]byte, len(ciphertext))
	stream.XORKeyStream(plaintext, ciphertext)

	return string(plaintext[:domainLen]), nil
}

// MustVpnHashToDomain 不返回错误的版本
func MustVpnHashToDomain(hash string) string {
	d, err := VpnHashToDomain(hash)
	if err != nil {
		return hash
	}
	return d
}

// BuildVpnURL 根据内部域名、路径和协议生成完整的 VPN 代理 URL
func BuildVpnURL(domain, path, protocol string) string {
	hash := DomainToVpnHash(domain)
	if len(path) > 0 && path[0] != '/' {
		path = "/" + path
	}
	return fmt.Sprintf("https://vpncas.ahut.edu.cn/%s/%s%s", protocol, hash, path)
}

// rightPad 将数据补齐到 segmentSize 的倍数，填充字符 '0'
func rightPad[T ~string | ~[]byte](data T, segmentSize int) T {
	remain := len(data) % segmentSize
	if remain == 0 {
		return data
	}
	padLen := segmentSize - remain
	result := make([]byte, len(data)+padLen)
	copy(result, []byte(data))
	for i := range padLen {
		result[len(data)+i] = '0'
	}
	return T(result)
}

// VpnCasLoginResponse VPNCAS 绑定/登录响应
type VpnCasLoginResponse struct {
	Message string `json:"message"`
}

// VpnSystemInfo 内部系统信息
type VpnSystemInfo struct {
	Hash     string // VPN Hash
	Protocol string // 内部协议 http/https
	Host     string // 内部域名
}

// VpnHashMapping 已知 VPN Hash 映射表
var VpnHashMapping = map[string]VpnSystemInfo{
	"cas": {
		Hash:     DomainToVpnHash("cas.paas.ahut.edu.cn"),
		Protocol: "https",
		Host:     "cas.paas.ahut.edu.cn",
	},
	// casSSO: jwxt SSO 登录使用的 CAS 域名（与统一认证 cas.paas 不同）
	"casSSO": {
		Hash:     DomainToVpnHash("cas.ahut.edu.cn"),
		Protocol: "https",
		Host:     "cas.ahut.edu.cn",
	},
	"jwxt": {
		Hash:     DomainToVpnHash("jwxt.ahut.edu.cn"),
		Protocol: "http",
		Host:     "jwxt.ahut.edu.cn",
	},
	"jwc": {
		Hash:     DomainToVpnHash("jwc.ahut.edu.cn"),
		Protocol: "https",
		Host:     "jwc.ahut.edu.cn",
	},
	"smart": {
		Hash:     DomainToVpnHash("smart.ahut.edu.cn"),
		Protocol: "https",
		Host:     "smart.ahut.edu.cn",
	},
	"jxpg": {
		Hash:     DomainToVpnHash("jxpg.ahut.edu.cn"),
		Protocol: "https",
		Host:     "jxpg.ahut.edu.cn",
	},
	"xnfz": {
		Hash:     DomainToVpnHash("xnfz.ahut.edu.cn"),
		Protocol: "https",
		Host:     "xnfz.ahut.edu.cn",
	},
	"www": {
		Hash:     DomainToVpnHash("www.ahut.edu.cn"),
		Protocol: "https",
		Host:     "www.ahut.edu.cn",
	},
}
