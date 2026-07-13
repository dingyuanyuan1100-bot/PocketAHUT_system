package config

// Deprecated: 使用 GetConfig().Client.HTTPProxy 替代。
func ClientHTTPProxy() string {
	ensureInitialized()
	return currentConfig.Client.HTTPProxy
}

// Deprecated: 使用 GetConfig().Client.JwxtVpnEnabled 替代。
func JwxtVpnEnabled() bool {
	ensureInitialized()
	return currentConfig.Client.JwxtVpnEnabled
}

// Deprecated: 使用 GetConfig().Electricity.Username 替代。
func ElectricityUsername() string {
	ensureInitialized()
	return currentConfig.Electricity.Username
}

// Deprecated: 使用 GetConfig().Electricity.Password 替代。
func ElectricityPassword() string {
	ensureInitialized()
	return currentConfig.Electricity.Password
}

// Deprecated: 使用 GetConfig().Auth.JWTSecret 替代。
func JWTSecret() string {
	ensureInitialized()
	return currentConfig.Auth.JWTSecret
}

// SysPasswordEncryptKey 返回子系统密码加密密钥。
//
// Deprecated: 使用 GetConfig().Database.SysPasswordEncryptKey 替代。
func SysPasswordEncryptKey() string {
	ensureInitialized()
	return currentConfig.Database.SysPasswordEncryptKey
}

// Deprecated: 使用 GetConfig().Auth.AdminSecret 替代。
func AdminSecret() string {
	ensureInitialized()
	return currentConfig.Auth.AdminSecret
}
