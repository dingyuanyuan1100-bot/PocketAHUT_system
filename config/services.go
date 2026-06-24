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

func MailHost() string {
	ensureInitialized()
	return currentConfig.Mail.Host
}

func MailPort() int {
	ensureInitialized()
	return currentConfig.Mail.Port
}

func MailUsername() string {
	ensureInitialized()
	return currentConfig.Mail.Username
}

func MailPassword() string {
	ensureInitialized()
	return currentConfig.Mail.Password
}

func MailFrom() string {
	ensureInitialized()
	return currentConfig.Mail.From
}

func MailFromName() string {
	ensureInitialized()
	return currentConfig.Mail.FromName
}

func MailUseTLS() bool {
	ensureInitialized()
	return currentConfig.Mail.UseTLS
}

func MailTimeout() int {
	ensureInitialized()
	return currentConfig.Mail.Timeout
}
