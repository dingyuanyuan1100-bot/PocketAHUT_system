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

func AutoDisableGradeDays() int {
	ensureInitialized()
	return currentConfig.Scheduler.AutoDisableGradeDays
}

func AutoDisableElectricityDays() int {
	ensureInitialized()
	return currentConfig.Scheduler.AutoDisableElectricityDays
}

func RateLimit() RateLimitConfig {
	ensureInitialized()
	return currentConfig.RateLimit
}

func CampusMapRouteEngine() string { ensureInitialized(); return currentConfig.CampusMap.RouteEngine }
func CampusMapTencentKey() string  { ensureInitialized(); return currentConfig.CampusMap.TencentKey }
func CampusMapTencentSecret() string {
	ensureInitialized()
	return currentConfig.CampusMap.TencentSecret
}
func CampusMapRequireBenchmarkApproval() bool {
	ensureInitialized()
	return currentConfig.CampusMap.RequireBenchmarkApproval
}
func CampusMapUploadDir() string { ensureInitialized(); return currentConfig.CampusMap.UploadDir }
func CampusMapPublicBaseURL() string {
	ensureInitialized()
	return currentConfig.CampusMap.PublicBaseURL
}
func CampusMapPlaceImageMaxMB() int64 {
	ensureInitialized()
	return currentConfig.CampusMap.PlaceImageMaxMB
}
func CampusMapOverlayImageMaxMB() int64 {
	ensureInitialized()
	return currentConfig.CampusMap.OverlayImageMaxMB
}
