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
