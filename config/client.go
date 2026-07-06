package config

func ClientHTTPProxy() string {
	ensureInitialized()
	return currentConfig.Client.HTTPProxy
}

func JwxtVpnEnabled() bool {
	ensureInitialized()
	return currentConfig.Client.JwxtVpnEnabled
}

func ElectricityUsername() string {
	ensureInitialized()
	return currentConfig.Electricity.Username
}

func ElectricityPassword() string {
	ensureInitialized()
	return currentConfig.Electricity.Password
}

func JWTSecret() string {
	ensureInitialized()
	return currentConfig.Auth.JWTSecret
}

// SysPasswordEncryptKey 返回子系统密码加密密钥（任意字符串，通过 SHA-256 派生为 32 字节 AES-256 密钥）
// 若未设置，返回空 string，表示不启用加密。
func SysPasswordEncryptKey() string {
	ensureInitialized()
	return currentConfig.Database.SysPasswordEncryptKey
}

func AdminSecret() string {
	ensureInitialized()
	return currentConfig.Auth.AdminSecret
}
