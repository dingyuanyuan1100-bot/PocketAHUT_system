package types

import (
	"encoding/hex"
	"fmt"
	"sync"
)

// VPN Hash 算法常量
// 算法：流密码模式，hash = hex(key) + hex(domain XOR keystream)
const (
	vpnKeyHex       = "77726476706e69737468656265737421"          // key 的 hex 编码
	vpnKeystreamHex = "909721fc475008301e68e9ccf83543553dec420a" // 固定密钥流
)

var (
	vpnKeystreamOnce sync.Once
	vpnKeystream     []byte
)

func getVpnKeystream() []byte {
	vpnKeystreamOnce.Do(func() {
		var err error
		vpnKeystream, err = hex.DecodeString(vpnKeystreamHex)
		if err != nil {
			panic("vpn keystream hex decode failed: " + err.Error())
		}
	})
	return vpnKeystream
}

// DomainToVpnHash 内部域名 → VPN Hash
// 示例: "jwxt.ahut.edu.cn" → "77726476706e69737468656265737421fae05988693160456a468ca88d1b203b"
func DomainToVpnHash(domain string) string {
	ks := getVpnKeystream()
	db := []byte(domain)
	cipher := make([]byte, len(db))
	for i := range db {
		cipher[i] = db[i] ^ ks[i]
	}
	return vpnKeyHex + hex.EncodeToString(cipher)
}

// VpnHashToDomain VPN Hash → 内部域名
// 示例: "77726476706e69737468656265737421fae05988693160456a468ca88d1b203b" → "jwxt.ahut.edu.cn"
func VpnHashToDomain(hash string) (string, error) {
	if len(hash) <= len(vpnKeyHex) {
		return "", fmt.Errorf("hash 长度不足: %d", len(hash))
	}
	ks := getVpnKeystream()
	cipherHex := hash[len(vpnKeyHex):]
	cipher, err := hex.DecodeString(cipherHex)
	if err != nil {
		return "", fmt.Errorf("hash hex 解码失败: %w", err)
	}
	domain := make([]byte, len(cipher))
	for i := range cipher {
		domain[i] = cipher[i] ^ ks[i]
	}
	return string(domain), nil
}

// MustVpnHashToDomain 不返回错误的版本，出错时返回原始 hash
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
