package config

import (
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

	if cfg.Scheduler.AirThreshold == 0 {
		cfg.Scheduler.AirThreshold = 10.0
	}
	if cfg.Scheduler.RoomThreshold == 0 {
		cfg.Scheduler.RoomThreshold = 5.0
	}
	if cfg.Scheduler.AutoDisableGradeCount == 0 {
		cfg.Scheduler.AutoDisableGradeCount = 7
	}
	if cfg.Scheduler.AutoDisableElectricityCount == 0 {
		cfg.Scheduler.AutoDisableElectricityCount = 15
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

	// 食堂缓存 TTL 默认值（秒）
	if cfg.Canteen.CacheTTLWindows == 0 {
		cfg.Canteen.CacheTTLWindows = 300
	}
	if cfg.Canteen.CacheTTLCategories == 0 {
		cfg.Canteen.CacheTTLCategories = 300
	}
	if cfg.Canteen.CacheTTLDishes == 0 {
		cfg.Canteen.CacheTTLDishes = 120
	}
	if cfg.Canteen.CacheTTLCompare == 0 {
		cfg.Canteen.CacheTTLCompare = 120
	}

	// 性能监控默认值
	if cfg.PerfMetrics.Enabled == nil {
		enabled := true
		cfg.PerfMetrics.Enabled = &enabled
	}
	if cfg.PerfMetrics.BucketMinutes == 0 {
		cfg.PerfMetrics.BucketMinutes = 5
	}
	if cfg.PerfMetrics.FlushInterval == 0 {
		cfg.PerfMetrics.FlushInterval = 5
	}
	if cfg.PerfMetrics.RetentionDays == 0 {
		cfg.PerfMetrics.RetentionDays = 7
	}

	if cfg.Chaoxing.Timeout == 0 {
		cfg.Chaoxing.Timeout = 60
	}
}
