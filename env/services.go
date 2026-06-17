package env

// 从环境变量获取"REDIS_CONN_STRING"变量
//
// 此变量为非必须的变量项
func RedisConnString() string {
	return String("REDIS_CONN_STRING", false)
}

// 从环境变量获取"REDIS_POOL_SIZE"变量
//
// 若未设置，则使用默认值 10
func RedisPoolSize() int {
	return IntOrDefault("REDIS_POOL_SIZE", 10)
}

// 从环境变量获取"SQL_DSN"变量
//
// 此变量为必须的变量项
func SQLDSN() string {
	return String("SQL_DSN", true)
}

// 从环境变量获取"SQL_MAX_IDLE_CONNS"变量
//
// 若未设置，则使用默认值 10
func SQLMaxIdleConns() int {
	return IntOrDefault("SQL_MAX_IDLE_CONNS", 10)
}

// 从环境变量获取"SQL_MAX_OPEN_CONNS"变量
//
// 若未设置，则使用默认值 50
func SQLMaxOpenConns() int {
	return IntOrDefault("SQL_MAX_OPEN_CONNS", 50)
}

// 从环境变量获取"SQL_MAX_LIFETIME"变量
//
// 若未设置，则使用默认值 1800 秒
func SQLMaxLifetime() int {
	return IntOrDefault("SQL_MAX_LIFETIME", 1800)
}

// 从环境变量获取"WECHAT_APPID"变量
//
// 此变量为非必须的变量项
func WeChatAppID() string {
	return String("WECHAT_APPID", false)
}

// 从环境变量获取"WECHAT_APPSECRET"变量
//
// 此变量为非必须的变量项
func WeChatAppSecret() string {
	return String("WECHAT_APPSECRET", false)
}
