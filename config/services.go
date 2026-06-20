package config

func RedisConnString() string {
	ensureInitialized()
	return currentConfig.Redis.ConnString
}

func RedisPoolSize() int {
	ensureInitialized()
	return currentConfig.Redis.PoolSize
}

func SQLDSN() string {
	ensureInitialized()
	return currentConfig.Database.DSN
}

func SQLMaxIdleConns() int {
	ensureInitialized()
	return currentConfig.Database.MaxIdleConns
}

func SQLMaxOpenConns() int {
	ensureInitialized()
	return currentConfig.Database.MaxOpenConns
}

func SQLMaxLifetime() int {
	ensureInitialized()
	return currentConfig.Database.MaxLifetime
}

func WeChatAppID() string {
	ensureInitialized()
	return currentConfig.WeChat.AppID
}

func WeChatAppSecret() string {
	ensureInitialized()
	return currentConfig.WeChat.AppSecret
}
