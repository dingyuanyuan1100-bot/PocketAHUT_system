package env

// 从环境变量获取"CLIENT_HTTP_PROXY"变量
//
// 此变量为非必须的变量项
func ClientHTTPProxy() string {
	return String("CLIENT_HTTP_PROXY", false)
}

// 从环境变量获取"ELECTRICITY_USERNAME"变量
//
// 此变量为必须的变量项
func ElectricityUsername() string {
	return String("ELECTRICITY_USERNAME", true)
}

// 从环境变量获取"ELECTRICITY_PASSWORD"变量
//
// 此变量为必须的变量项
func ElectricityPassword() string {
	return String("ELECTRICITY_PASSWORD", true)
}

// 从环境变量获取"JWT_SECRET"变量
//
// 此变量为必须的变量项
func JWTSecret() string {
	return String("JWT_SECRET", true)
}

// SysPasswordEncryptKey 返回子系统密码加密密钥（任意字符串，通过 SHA-256 派生为 32 字节 AES-256 密钥）
//
// 对应环境变量 SYS_PASSWORD_ENCRYPT_KEY。
// 若未设置，返回空 string，表示不启用加密。
func SysPasswordEncryptKey() string {
	return String("SYS_PASSWORD_ENCRYPT_KEY", false)
}
