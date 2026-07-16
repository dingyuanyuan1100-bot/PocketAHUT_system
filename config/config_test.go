package config

import (
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func fullTestConfig() Config {
	return Config{
		App: AppConfig{
			ConfigVersion: "v-test",
			GinMode:       "DEBUG",
			Port:          8088,
			LogDir:        "./test-logs",
			Debug:         true,
			Timezone:      "UTC",
		},
		Auth: AuthConfig{
			JWTSecret:   "jwt-secret",
			AdminSecret: "admin-secret",
		},
		Dorm: DormConfig{TaskID: "dorm-task"},
		Database: DatabaseConfig{
			DSN:                   "postgres://user:pass@localhost:5432/campus_test",
			MaxIdleConns:          3,
			MaxOpenConns:          9,
			MaxLifetime:           120,
			SysPasswordEncryptKey: "sys-key",
		},
		Redis: RedisConfig{
			ConnString: "redis://localhost:6379/15",
			PoolSize:   6,
		},
		Client: ClientConfig{HTTPProxy: "http://127.0.0.1:7890", JwxtVpnEnabled: true},
		Electricity: ElectricityConfig{
			Username: "electric-user",
			Password: "electric-pass",
		},
		Mail: MailConfig{
			Host:     "smtp.example.com",
			Port:     2525,
			Username: "mailer",
			Password: "mail-pass",
			From:     "noreply@example.com",
			FromName: "Campus",
			UseTLS:   true,
			Timeout:  20,
		},
		EmailVerify: EmailVerifyConfig{
			CodeLength: 8,
			CodeTTL:    900,
			SendGap:    120,
		},
		Scheduler: SchedulerConfig{
			Enabled:                    true,
			AirThreshold:               11.5,
			RoomThreshold:              6.5,
			AutoDisableGradeDays:       8,
			AutoDisableElectricityDays: 16,
		},
		WeChat: WeChatConfig{
			AppID:     "wx-app-id",
			AppSecret: "wx-secret",
		},
	}
}

func TestSetForTestingExposesAppAndAuthGetters(t *testing.T) {
	SetForTesting(fullTestConfig())
	cfg := GetConfig()

	require.Equal(t, "v-test", cfg.App.ConfigVersion)
	require.Equal(t, "debug", cfg.App.GinMode)
	require.Equal(t, "8088", strconv.Itoa(cfg.App.Port))
	require.Equal(t, "./test-logs", cfg.App.LogDir)
	require.True(t, cfg.App.Debug)
	require.Equal(t, "UTC", cfg.App.Timezone)
	require.Equal(t, "dorm-task", cfg.Dorm.TaskID)
	require.Equal(t, "jwt-secret", cfg.Auth.JWTSecret)
	require.Equal(t, "admin-secret", cfg.Auth.AdminSecret)
}

func TestSetForTestingExposesClientAndServiceGetters(t *testing.T) {
	SetForTesting(fullTestConfig())
	cfg := GetConfig()

	require.Equal(t, "http://127.0.0.1:7890", cfg.Client.HTTPProxy)
	require.True(t, cfg.Client.JwxtVpnEnabled)
	require.Equal(t, "electric-user", cfg.Electricity.Username)
	require.Equal(t, "electric-pass", cfg.Electricity.Password)
	require.Equal(t, "redis://localhost:6379/15", cfg.Redis.ConnString)
	require.Equal(t, 6, cfg.Redis.PoolSize)
	require.Equal(t, "postgres://user:pass@localhost:5432/campus_test", cfg.Database.DSN)
	require.Equal(t, 3, cfg.Database.MaxIdleConns)
	require.Equal(t, 9, cfg.Database.MaxOpenConns)
	require.Equal(t, 120, cfg.Database.MaxLifetime)
	require.Equal(t, "sys-key", cfg.Database.SysPasswordEncryptKey)
	require.Equal(t, "wx-app-id", cfg.WeChat.AppID)
	require.Equal(t, "wx-secret", cfg.WeChat.AppSecret)
}

func TestSetForTestingExposesEmailVerifyAndSchedulerGetters(t *testing.T) {
	SetForTesting(fullTestConfig())
	cfg := GetConfig()

	require.Equal(t, 8, cfg.EmailVerify.CodeLength)
	require.Equal(t, 900*time.Second, time.Duration(cfg.EmailVerify.CodeTTL)*time.Second)
	require.Equal(t, 120*time.Second, time.Duration(cfg.EmailVerify.SendGap)*time.Second)
	require.True(t, cfg.Scheduler.Enabled)
	require.Equal(t, 11.5, cfg.Scheduler.AirThreshold)
	require.Equal(t, 6.5, cfg.Scheduler.RoomThreshold)
	require.Equal(t, 8, cfg.Scheduler.AutoDisableGradeDays)
	require.Equal(t, 16, cfg.Scheduler.AutoDisableElectricityDays)
}

func TestSetForTestingExposesRateLimitGetters(t *testing.T) {
	cfg := fullTestConfig()
	cfg.RateLimit = RateLimitConfig{
		Auth:   RateLimitBucketConfig{Rate: 3, Burst: 5},
		API:    RateLimitBucketConfig{Rate: 25, Burst: 50},
		Public: RateLimitBucketConfig{Rate: 15, Burst: 30},
	}
	SetForTesting(cfg)

	rl := GetConfig().RateLimit
	require.Equal(t, 3.0, rl.Auth.Rate)
	require.Equal(t, 5, rl.Auth.Burst)
	require.Equal(t, 25.0, rl.API.Rate)
	require.Equal(t, 50, rl.API.Burst)
	require.Equal(t, 15.0, rl.Public.Rate)
	require.Equal(t, 30, rl.Public.Burst)
}

func TestCampusMapTencentEnvironmentOverridesAndOptionalBenchmarkGate(t *testing.T) {
	t.Setenv("CAMPUS_MAP_TENCENT_KEY", "env-tencent-key")
	t.Setenv("CAMPUS_MAP_TENCENT_SECRET", "env-tencent-secret")
	t.Setenv("CAMPUS_MAP_ROUTE_ENGINE", "tencent")
	cfg := fullTestConfig()
	cfg.CampusMap.RequireBenchmarkApproval = true
	SetForTesting(cfg)

	campusMap := GetConfig().CampusMap
	require.Equal(t, "tencent", campusMap.RouteEngine)
	require.Equal(t, "env-tencent-key", campusMap.TencentKey)
	require.Equal(t, "env-tencent-secret", campusMap.TencentSecret)
	require.True(t, campusMap.RequireBenchmarkApproval)
}

func TestValidateConfigRejectsTencentEngineWithoutKey(t *testing.T) {
	t.Setenv("CAMPUS_MAP_TENCENT_KEY", "")
	t.Setenv("CAMPUS_MAP_TENCENT_SECRET", "")
	t.Setenv("CAMPUS_MAP_ROUTE_ENGINE", "")
	cfg := fullTestConfig()
	cfg.CampusMap.RouteEngine = "tencent"
	applyDefaults(&cfg)

	require.EqualError(t, validateConfig(cfg), "启用腾讯路线时必须配置 campus_map.tencent_key 或环境变量 CAMPUS_MAP_TENCENT_KEY")
}

func TestSetForTestingAppliesDefaultsAndTrimsValues(t *testing.T) {
	SetForTesting(Config{
		App: AppConfig{
			ConfigVersion: "  v-trimmed  ",
			GinMode:       "RELEASE",
			LogDir:        "  ./logs-with-space  ",
		},
		Auth: AuthConfig{
			JWTSecret:   "  jwt-secret  ",
			AdminSecret: "  admin-secret  ",
		},
		Dorm: DormConfig{TaskID: "  dorm-task  "},
		Database: DatabaseConfig{
			DSN:                   "  dsn  ",
			SysPasswordEncryptKey: "  sys-key  ",
		},
		Redis: RedisConfig{ConnString: "  redis://localhost:6379/15  "},
		Client: ClientConfig{
			HTTPProxy: "  http://proxy.local  ",
		},
		Electricity: ElectricityConfig{
			Username: "  electric-user  ",
			Password: "  electric-pass  ",
		},
		Mail: MailConfig{
			Host:     "  smtp.example.com  ",
			Username: "  mailer  ",
			Password: "  mail-pass  ",
			From:     "  noreply@example.com  ",
			FromName: "  Campus  ",
		},
		WeChat: WeChatConfig{
			AppID:     "  wx-app-id  ",
			AppSecret: "  wx-secret  ",
		},
	})

	cfg := GetConfig()

	require.Equal(t, "v-trimmed", cfg.App.ConfigVersion)
	require.Equal(t, "release", cfg.App.GinMode)
	require.Equal(t, "3000", strconv.Itoa(cfg.App.Port))
	require.Equal(t, "./logs-with-space", cfg.App.LogDir)
	require.Equal(t, "Asia/Shanghai", cfg.App.Timezone)
	require.Equal(t, "jwt-secret", cfg.Auth.JWTSecret)
	require.Equal(t, "admin-secret", cfg.Auth.AdminSecret)
	require.Equal(t, "dorm-task", cfg.Dorm.TaskID)
	require.Equal(t, "dsn", cfg.Database.DSN)
	require.Equal(t, 10, cfg.Database.MaxIdleConns)
	require.Equal(t, 50, cfg.Database.MaxOpenConns)
	require.Equal(t, 1800, cfg.Database.MaxLifetime)
	require.Equal(t, "sys-key", cfg.Database.SysPasswordEncryptKey)
	require.Equal(t, "redis://localhost:6379/15", cfg.Redis.ConnString)
	require.Equal(t, 10, cfg.Redis.PoolSize)
	require.Equal(t, "http://proxy.local", cfg.Client.HTTPProxy)
	require.False(t, cfg.Client.JwxtVpnEnabled)
	require.Equal(t, "electric-user", cfg.Electricity.Username)
	require.Equal(t, "electric-pass", cfg.Electricity.Password)
	require.Equal(t, "smtp.example.com", cfg.Mail.Host)
	require.Equal(t, 465, cfg.Mail.Port)
	require.Equal(t, "mailer", cfg.Mail.Username)
	require.Equal(t, "mail-pass", cfg.Mail.Password)
	require.Equal(t, "noreply@example.com", cfg.Mail.From)
	require.Equal(t, "Campus", cfg.Mail.FromName)
	require.Equal(t, 10, cfg.Mail.Timeout)
	require.Equal(t, 6, cfg.EmailVerify.CodeLength)
	require.Equal(t, 600*time.Second, time.Duration(cfg.EmailVerify.CodeTTL)*time.Second)
	require.Equal(t, 60*time.Second, time.Duration(cfg.EmailVerify.SendGap)*time.Second)
	require.False(t, cfg.Scheduler.Enabled)
	require.Equal(t, 10.0, cfg.Scheduler.AirThreshold)
	require.Equal(t, 5.0, cfg.Scheduler.RoomThreshold)
	require.Equal(t, 7, cfg.Scheduler.AutoDisableGradeDays)
	require.Equal(t, 15, cfg.Scheduler.AutoDisableElectricityDays)
	// rate limit 默认值
	rl := cfg.RateLimit
	require.Equal(t, 5.0, rl.Auth.Rate)
	require.Equal(t, 10, rl.Auth.Burst)
	require.Equal(t, 30.0, rl.API.Rate)
	require.Equal(t, 60, rl.API.Burst)
	require.Equal(t, 20.0, rl.Public.Rate)
	require.Equal(t, 40, rl.Public.Burst)
	require.Equal(t, "wx-app-id", cfg.WeChat.AppID)
	require.Equal(t, "wx-secret", cfg.WeChat.AppSecret)
}
