package config

import "time"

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

func EmailVerifyCodeLength() int {
	ensureInitialized()
	return currentConfig.EmailVerify.CodeLength
}

func EmailVerifyCodeTTL() time.Duration {
	ensureInitialized()
	return time.Duration(currentConfig.EmailVerify.CodeTTL) * time.Second
}

func EmailVerifySendGap() time.Duration {
	ensureInitialized()
	return time.Duration(currentConfig.EmailVerify.SendGap) * time.Second
}

func SchedulerEnabled() bool {
	ensureInitialized()
	return currentConfig.Scheduler.Enabled
}

func AirThreshold() float64 {
	ensureInitialized()
	return currentConfig.Scheduler.AirThreshold
}

func RoomThreshold() float64 {
	ensureInitialized()
	return currentConfig.Scheduler.RoomThreshold
}
