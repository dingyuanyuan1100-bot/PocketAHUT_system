package config

import (
	"os"
	"strings"
)

func applyDefaults(cfg *Config) {
	if cfg.App.GinMode == "" {
		cfg.App.GinMode = "release"
	}
	if cfg.App.Port == 0 {
		cfg.App.Port = 3000
	}
	if cfg.App.LogDir == "" {
		cfg.App.LogDir = "./logs"
	}
	if cfg.Database.MaxIdleConns == 0 {
		cfg.Database.MaxIdleConns = 10
	}
	if cfg.Database.MaxOpenConns == 0 {
		cfg.Database.MaxOpenConns = 50
	}
	if cfg.Database.MaxLifetime == 0 {
		cfg.Database.MaxLifetime = 1800
	}
	if cfg.Redis.PoolSize == 0 {
		cfg.Redis.PoolSize = 10
	}
	if cfg.Mail.Port == 0 {
		cfg.Mail.Port = 465
	}
	if cfg.Mail.Timeout == 0 {
		cfg.Mail.Timeout = 10
	}
	if cfg.EmailVerify.CodeLength == 0 {
		cfg.EmailVerify.CodeLength = 6
	}
	if cfg.EmailVerify.CodeTTL == 0 {
		cfg.EmailVerify.CodeTTL = 600
	}
	if cfg.EmailVerify.SendGap == 0 {
		cfg.EmailVerify.SendGap = 60
	}

	if cfg.App.Timezone == "" {
		cfg.App.Timezone = "Asia/Shanghai"
	}
	if cfg.CampusMap.RouteEngine == "" {
		cfg.CampusMap.RouteEngine = "disabled"
	}
	if cfg.CampusMap.UploadDir == "" {
		cfg.CampusMap.UploadDir = "./uploads/campus-map"
	}
	if cfg.CampusMap.PublicBaseURL == "" {
		cfg.CampusMap.PublicBaseURL = "/uploads/campus-map"
	}
	if cfg.CampusMap.PlaceImageMaxMB == 0 {
		cfg.CampusMap.PlaceImageMaxMB = 5
	}
	if cfg.CampusMap.OverlayImageMaxMB == 0 {
		cfg.CampusMap.OverlayImageMaxMB = 20
	}

	cfg.App.GinMode = strings.ToLower(cfg.App.GinMode)
	cfg.App.ConfigVersion = strings.TrimSpace(cfg.App.ConfigVersion)
	cfg.Auth.JWTSecret = strings.TrimSpace(cfg.Auth.JWTSecret)
	cfg.Dorm.TaskID = strings.TrimSpace(cfg.Dorm.TaskID)
	cfg.Database.DSN = strings.TrimSpace(cfg.Database.DSN)
	cfg.Electricity.Username = strings.TrimSpace(cfg.Electricity.Username)
	cfg.Electricity.Password = strings.TrimSpace(cfg.Electricity.Password)
	cfg.WeChat.AppID = strings.TrimSpace(cfg.WeChat.AppID)
	cfg.WeChat.AppSecret = strings.TrimSpace(cfg.WeChat.AppSecret)
	cfg.Redis.ConnString = strings.TrimSpace(cfg.Redis.ConnString)
	cfg.Client.HTTPProxy = strings.TrimSpace(cfg.Client.HTTPProxy)
	cfg.Database.SysPasswordEncryptKey = strings.TrimSpace(cfg.Database.SysPasswordEncryptKey)
	cfg.Mail.Host = strings.TrimSpace(cfg.Mail.Host)
	cfg.Mail.Username = strings.TrimSpace(cfg.Mail.Username)
	cfg.Mail.Password = strings.TrimSpace(cfg.Mail.Password)
	cfg.Mail.From = strings.TrimSpace(cfg.Mail.From)
	cfg.Mail.FromName = strings.TrimSpace(cfg.Mail.FromName)
	cfg.App.LogDir = strings.TrimSpace(cfg.App.LogDir)
	cfg.Auth.AdminSecret = strings.TrimSpace(cfg.Auth.AdminSecret)
	cfg.CampusMap.RouteEngine = strings.ToLower(strings.TrimSpace(cfg.CampusMap.RouteEngine))
	cfg.CampusMap.TencentKey = strings.TrimSpace(cfg.CampusMap.TencentKey)
	cfg.CampusMap.TencentSecret = strings.TrimSpace(cfg.CampusMap.TencentSecret)
	cfg.CampusMap.UploadDir = strings.TrimSpace(cfg.CampusMap.UploadDir)
	cfg.CampusMap.PublicBaseURL = strings.TrimRight(strings.TrimSpace(cfg.CampusMap.PublicBaseURL), "/")
	// 生产环境优先通过环境变量注入腾讯密钥，避免密钥进入配置文件或 Git。
	if value := strings.TrimSpace(os.Getenv("CAMPUS_MAP_TENCENT_KEY")); value != "" {
		cfg.CampusMap.TencentKey = value
	}
	if value := strings.TrimSpace(os.Getenv("CAMPUS_MAP_TENCENT_SECRET")); value != "" {
		cfg.CampusMap.TencentSecret = value
	}
	if value := strings.ToLower(strings.TrimSpace(os.Getenv("CAMPUS_MAP_ROUTE_ENGINE"))); value != "" {
		cfg.CampusMap.RouteEngine = value
	}

	if cfg.Scheduler.AirThreshold == 0 {
		cfg.Scheduler.AirThreshold = 10.0
	}
	if cfg.Scheduler.RoomThreshold == 0 {
		cfg.Scheduler.RoomThreshold = 5.0
	}
	if cfg.Scheduler.AutoDisableGradeDays == 0 {
		cfg.Scheduler.AutoDisableGradeDays = 7
	}
	if cfg.Scheduler.AutoDisableElectricityDays == 0 {
		cfg.Scheduler.AutoDisableElectricityDays = 15
	}

	if cfg.RateLimit.Auth.Rate == 0 {
		cfg.RateLimit.Auth.Rate = 5
	}
	if cfg.RateLimit.Auth.Burst == 0 {
		cfg.RateLimit.Auth.Burst = 10
	}
	if cfg.RateLimit.API.Rate == 0 {
		cfg.RateLimit.API.Rate = 30
	}
	if cfg.RateLimit.API.Burst == 0 {
		cfg.RateLimit.API.Burst = 60
	}
	if cfg.RateLimit.Public.Rate == 0 {
		cfg.RateLimit.Public.Rate = 20
	}
	if cfg.RateLimit.Public.Burst == 0 {
		cfg.RateLimit.Public.Burst = 40
	}
}
