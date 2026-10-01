package config

import (
	"strings"
)

// applyDefaults 填充所有零值字段的默认配置，并对字符串字段做归一化。
// 按配置段落拆分为独立函数，避免单函数因字段众多而膨胀。
func applyDefaults(cfg *Config) {
	applyAppDefaults(cfg)
	applyDatabaseDefaults(cfg)
	applyRedisDefaults(cfg)
	applyEmailVerifyDefaults(cfg)
	applySchedulerDefaults(cfg)
	applyRateLimitDefaults(cfg)
	applyCanteenDefaults(cfg)
	applyPerfMetricsDefaults(cfg)
	applyChaoxingDefaults(cfg)
	normalizeStringFields(cfg)
}

// applyAppDefaults 填充 [app] 段默认值。
func applyAppDefaults(cfg *Config) {
	if cfg.App.GinMode == "" {
		cfg.App.GinMode = "release"
	}
	if cfg.App.Port == 0 {
		cfg.App.Port = 3000
	}
	if cfg.App.LogDir == "" {
		cfg.App.LogDir = "./logs"
	}
	if cfg.App.Timezone == "" {
		cfg.App.Timezone = "Asia/Shanghai"
	}
}

// applyDatabaseDefaults 填充 [database] 段默认值。
func applyDatabaseDefaults(cfg *Config) {
	if cfg.Database.MaxIdleConns == 0 {
		cfg.Database.MaxIdleConns = 10
	}
	if cfg.Database.MaxOpenConns == 0 {
		cfg.Database.MaxOpenConns = 50
	}
	if cfg.Database.MaxLifetime == 0 {
		cfg.Database.MaxLifetime = 1800
	}
	if cfg.Database.AutoMigrate == nil {
		autoMigrate := true
		cfg.Database.AutoMigrate = &autoMigrate
	}
}

// applyRedisDefaults 填充 [redis] 段默认值。
func applyRedisDefaults(cfg *Config) {
	if cfg.Redis.PoolSize == 0 {
		cfg.Redis.PoolSize = 10
	}
}

// applyEmailVerifyDefaults 填充 [email_verify] 段默认值。
func applyEmailVerifyDefaults(cfg *Config) {
	if cfg.EmailVerify.CodeLength == 0 {
		cfg.EmailVerify.CodeLength = 6
	}
	if cfg.EmailVerify.CodeTTL == 0 {
		cfg.EmailVerify.CodeTTL = 600
	}
	if cfg.EmailVerify.SendGap == 0 {
		cfg.EmailVerify.SendGap = 60
	}
}

// applySchedulerDefaults 填充 [scheduler] 段默认值。
func applySchedulerDefaults(cfg *Config) {
	if cfg.Scheduler.AirThreshold == 0 {
		cfg.Scheduler.AirThreshold = 10.0
	}
	if cfg.Scheduler.RoomThreshold == 0 {
		cfg.Scheduler.RoomThreshold = 5.0
	}
}

// applyRateLimitDefaults 填充 [rate_limit] 段默认值。
func applyRateLimitDefaults(cfg *Config) {
	applyBucketDefaults(&cfg.RateLimit.Auth, 5, 10)
	applyBucketDefaults(&cfg.RateLimit.API, 30, 60)
	applyBucketDefaults(&cfg.RateLimit.Public, 20, 40)
}

// applyBucketDefaults 为单个令牌桶填充默认速率与突发容量。
func applyBucketDefaults(b *RateLimitBucketConfig, rate float64, burst int) {
	if b.Rate == 0 {
		b.Rate = rate
	}
	if b.Burst == 0 {
		b.Burst = burst
	}
}

// applyCanteenDefaults 填充食堂缓存 TTL 默认值（单位：秒）。
func applyCanteenDefaults(cfg *Config) {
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
}

// applyPerfMetricsDefaults 填充性能监控默认值。
func applyPerfMetricsDefaults(cfg *Config) {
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
}

// applyChaoxingDefaults 填充 [chaoxing] 段默认值。
func applyChaoxingDefaults(cfg *Config) {
	if cfg.Chaoxing.Timeout == 0 {
		cfg.Chaoxing.Timeout = 60
	}
}

// normalizeStringSlice 去除每项首尾空白并丢弃空项；全空时返回 nil（表示“未配置”）。
func normalizeStringSlice(items []string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// normalizeStringFields 去除字符串字段首尾空白，并统一 GinMode 大小写。
// 配置值常从环境变量或手写 toml 读入，易带空格，未归一化会导致比对/连接失败。
func normalizeStringFields(cfg *Config) {
	cfg.App.GinMode = strings.ToLower(cfg.App.GinMode)
	cfg.App.ConfigVersion = strings.TrimSpace(cfg.App.ConfigVersion)
	cfg.App.LogDir = strings.TrimSpace(cfg.App.LogDir)
	cfg.App.TrustedProxies = normalizeStringSlice(cfg.App.TrustedProxies)
	cfg.Auth.JWTSecret = strings.TrimSpace(cfg.Auth.JWTSecret)
	cfg.Auth.AdminSecret = strings.TrimSpace(cfg.Auth.AdminSecret)
	cfg.Auth.CredsEncryptionKey = strings.TrimSpace(cfg.Auth.CredsEncryptionKey)
	cfg.Jwxt.SemesterStartDate = strings.TrimSpace(cfg.Jwxt.SemesterStartDate)
	cfg.Dorm.TaskID = strings.TrimSpace(cfg.Dorm.TaskID)
	cfg.Dorm.BasicAuth = strings.TrimSpace(cfg.Dorm.BasicAuth)
	cfg.Database.DSN = strings.TrimSpace(cfg.Database.DSN)
	cfg.Database.SysPasswordEncryptKey = strings.TrimSpace(cfg.Database.SysPasswordEncryptKey)
	cfg.WeChat.AppID = strings.TrimSpace(cfg.WeChat.AppID)
	cfg.WeChat.AppSecret = strings.TrimSpace(cfg.WeChat.AppSecret)
	cfg.Dpai.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.Dpai.BaseURL), "/")
	cfg.Dpai.AccessToken = strings.TrimSpace(cfg.Dpai.AccessToken)
	cfg.Dpai.AppID = strings.TrimSpace(cfg.Dpai.AppID)
	cfg.Dpai.SystemPrompt = strings.TrimSpace(cfg.Dpai.SystemPrompt)
	cfg.Redis.ConnString = strings.TrimSpace(cfg.Redis.ConnString)
	cfg.Client.HTTPProxy = strings.TrimSpace(cfg.Client.HTTPProxy)
}
