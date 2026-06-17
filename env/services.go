package env

func RedisConnString() string {
	return String("REDIS_CONN_STRING")
}

func RedisPoolSize() int {
	return IntOrDefault("REDIS_POOL_SIZE", 10)
}

func SQLDSN() string {
	return String("SQL_DSN")
}

func SQLMaxIdleConns() int {
	return IntOrDefault("SQL_MAX_IDLE_CONNS", 10)
}

func SQLMaxOpenConns() int {
	return IntOrDefault("SQL_MAX_OPEN_CONNS", 50)
}

func SQLMaxLifetime() int {
	return IntOrDefault("SQL_MAX_LIFETIME", 1800)
}

func WeChatAppID() string {
	return String("WECHAT_APPID")
}

func WeChatAppSecret() string {
	return String("WECHAT_APPSECRET")
}
