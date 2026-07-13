package config

import "time"

// Deprecated: 使用 GetConfig().Redis.ConnString 替代。
func RedisConnString() string {
	ensureInitialized()
	return currentConfig.Redis.ConnString
}

// Deprecated: 使用 GetConfig().Redis.PoolSize 替代。
func RedisPoolSize() int {
	ensureInitialized()
	return currentConfig.Redis.PoolSize
}

// Deprecated: 使用 GetConfig().Database.DSN 替代。
func SQLDSN() string {
	ensureInitialized()
	return currentConfig.Database.DSN
}

// Deprecated: 使用 GetConfig().Database.MaxIdleConns 替代。
func SQLMaxIdleConns() int {
	ensureInitialized()
	return currentConfig.Database.MaxIdleConns
}

// Deprecated: 使用 GetConfig().Database.MaxOpenConns 替代。
func SQLMaxOpenConns() int {
	ensureInitialized()
	return currentConfig.Database.MaxOpenConns
}

// Deprecated: 使用 GetConfig().Database.MaxLifetime 替代。
func SQLMaxLifetime() int {
	ensureInitialized()
	return currentConfig.Database.MaxLifetime
}

// Deprecated: 使用 GetConfig().WeChat.AppID 替代。
func WeChatAppID() string {
	ensureInitialized()
	return currentConfig.WeChat.AppID
}

// Deprecated: 使用 GetConfig().WeChat.AppSecret 替代。
func WeChatAppSecret() string {
	ensureInitialized()
	return currentConfig.WeChat.AppSecret
}

// Deprecated: 使用 GetConfig().EmailVerify.CodeLength 替代。
func EmailVerifyCodeLength() int {
	ensureInitialized()
	return currentConfig.EmailVerify.CodeLength
}

// Deprecated: 使用 time.Duration(GetConfig().EmailVerify.CodeTTL) * time.Second 替代。
func EmailVerifyCodeTTL() time.Duration {
	ensureInitialized()
	return time.Duration(currentConfig.EmailVerify.CodeTTL) * time.Second
}

// Deprecated: 使用 time.Duration(GetConfig().EmailVerify.SendGap) * time.Second 替代。
func EmailVerifySendGap() time.Duration {
	ensureInitialized()
	return time.Duration(currentConfig.EmailVerify.SendGap) * time.Second
}

// Deprecated: 使用 GetConfig().Scheduler.Enabled 替代。
func SchedulerEnabled() bool {
	ensureInitialized()
	return currentConfig.Scheduler.Enabled
}

// Deprecated: 使用 GetConfig().Scheduler.AirThreshold 替代。
func AirThreshold() float64 {
	ensureInitialized()
	return currentConfig.Scheduler.AirThreshold
}

// Deprecated: 使用 GetConfig().Scheduler.RoomThreshold 替代。
func RoomThreshold() float64 {
	ensureInitialized()
	return currentConfig.Scheduler.RoomThreshold
}

// Deprecated: 使用 GetConfig().Scheduler.AutoDisableGradeDays 替代。
func AutoDisableGradeDays() int {
	ensureInitialized()
	return currentConfig.Scheduler.AutoDisableGradeDays
}

// Deprecated: 使用 GetConfig().Scheduler.AutoDisableElectricityDays 替代。
func AutoDisableElectricityDays() int {
	ensureInitialized()
	return currentConfig.Scheduler.AutoDisableElectricityDays
}

// Deprecated: 使用 GetConfig().RateLimit 替代。
func RateLimit() RateLimitConfig {
	ensureInitialized()
	return currentConfig.RateLimit
}
