package domain

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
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

// hashCache 固定域名 → hash 预计算缓存（包初始化时填满，运行期只读，天然并发安全）。
// 不用 len(VpnHashMapping) 初始化以避免与 VpnHashMapping 的初始化依赖循环。
var hashCache = make(map[string]string)

func init() {
	for _, info := range VpnHashMapping {
		hashCache[info.Host] = computeDomainHash(info.Host)
	}
}

// DomainToVpnHash 内部域名 → VPN Hash
// 使用 AES-128-CFB 加密，兼容 webvpn-converter 项目；结果按固定域名缓存
func DomainToVpnHash(domain string) string {
	if hash, ok := hashCache[domain]; ok {
		return hash
	}
	return computeDomainHash(domain)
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
	return fmt.Sprintf("%s/%s/%s%s", VpnCasBaseURL, protocol, hash, path)
}

// BuildVpnURLWithParams 构建 VPN 代理 URL（含查询参数），复用 BuildVpnURL。
func BuildVpnURLWithParams(domain, path, protocol string, params map[string]string) string {
	u := BuildVpnURL(domain, path, protocol)
	if encoded := EncodeKV(params); encoded != "" {
		u += "?" + encoded
	}
	return u
}

// EncodeKV 将 map[string]string 编码为 URL 查询串（空 map 返回空串）。
// 供查询参数与表单 body 复用（client 包表单编码、VPN URL 查询参数）。
// 支持并发调用（无共享状态）。
func EncodeKV(m map[string]string) string {
	q := make(url.Values, len(m))
	for k, v := range m {
		q.Set(k, v)
	}
	return q.Encode()
}

// BuildJwxtURL 构建 jwxt 的 VPN 代理 URL（自动补 /jsxsd 前缀 + 查询参数；已含前缀不重复）。
func BuildJwxtURL(path string, params map[string]string) string {
	info := VpnHashMapping["jwxt"]
	if !strings.HasPrefix(path, "/jsxsd") {
		path = "/jsxsd/" + strings.TrimPrefix(path, "/")
	}
	return BuildVpnURLWithParams(info.Host, path, info.Protocol, params)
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

// sysInfo 构造内部系统信息，保证 Hash 与 Host 始终来自同一域名。
func sysInfo(domain, protocol string) VpnSystemInfo {
	return VpnSystemInfo{
		Hash:     DomainToVpnHash(domain),
		Protocol: protocol,
		Host:     domain,
	}
}

// VpnHashMapping 已知 VPN Hash 映射表
var VpnHashMapping = map[string]VpnSystemInfo{
	"cas":    sysInfo("cas.paas.ahut.edu.cn", "https"),
	"casSSO": sysInfo("cas.ahut.edu.cn", "https"), // jwxt SSO 登录使用的 CAS 域名（与统一认证 cas.paas 不同）
	"jwxt":   sysInfo("jwxt.ahut.edu.cn", "http"),
	"jwc":    sysInfo("jwc.ahut.edu.cn", "https"),
	"smart":  sysInfo("smart.ahut.edu.cn", "https"),
	"jxpg":   sysInfo("jxpg.ahut.edu.cn", "https"),
	"xnfz":   sysInfo("xnfz.ahut.edu.cn", "https"),
	"www":    sysInfo("www.ahut.edu.cn", "https"),
}
