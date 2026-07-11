package config

import (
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

	require.Equal(t, "v-test", ConfigVersion())
	require.Equal(t, "debug", GinMode())
	require.Equal(t, "8088", ServerPort())
	require.Equal(t, "./test-logs", LogDir())
	require.True(t, DebugEnabled())
	require.Equal(t, "UTC", Timezone())
	require.Equal(t, "dorm-task", DormTaskID())
	require.Equal(t, "jwt-secret", JWTSecret())
	require.Equal(t, "admin-secret", AdminSecret())
}

func TestSetForTestingExposesClientAndServiceGetters(t *testing.T) {
	SetForTesting(fullTestConfig())

	require.Equal(t, "http://127.0.0.1:7890", ClientHTTPProxy())
	require.True(t, JwxtVpnEnabled())
	require.Equal(t, "electric-user", ElectricityUsername())
	require.Equal(t, "electric-pass", ElectricityPassword())
	require.Equal(t, "redis://localhost:6379/15", RedisConnString())
	require.Equal(t, 6, RedisPoolSize())
	require.Equal(t, "postgres://user:pass@localhost:5432/campus_test", SQLDSN())
	require.Equal(t, 3, SQLMaxIdleConns())
	require.Equal(t, 9, SQLMaxOpenConns())
	require.Equal(t, 120, SQLMaxLifetime())
	require.Equal(t, "sys-key", SysPasswordEncryptKey())
	require.Equal(t, "wx-app-id", WeChatAppID())
	require.Equal(t, "wx-secret", WeChatAppSecret())
}

func TestSetForTestingExposesEmailVerifyAndSchedulerGetters(t *testing.T) {
	SetForTesting(fullTestConfig())

	require.Equal(t, 8, EmailVerifyCodeLength())
	require.Equal(t, 900*time.Second, EmailVerifyCodeTTL())
	require.Equal(t, 120*time.Second, EmailVerifySendGap())
	require.True(t, SchedulerEnabled())
	require.Equal(t, 11.5, AirThreshold())
	require.Equal(t, 6.5, RoomThreshold())
	require.Equal(t, 8, AutoDisableGradeDays())
	require.Equal(t, 16, AutoDisableElectricityDays())
}

func TestSetForTestingExposesRateLimitGetters(t *testing.T) {
	cfg := fullTestConfig()
	cfg.RateLimit = RateLimitConfig{
		Auth:   RateLimitBucketConfig{Rate: 3, Burst: 5},
		API:    RateLimitBucketConfig{Rate: 25, Burst: 50},
		Public: RateLimitBucketConfig{Rate: 15, Burst: 30},
	}
	SetForTesting(cfg)

	rl := RateLimit()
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

	require.Equal(t, "tencent", CampusMapRouteEngine())
	require.Equal(t, "env-tencent-key", CampusMapTencentKey())
	require.Equal(t, "env-tencent-secret", CampusMapTencentSecret())
	require.True(t, CampusMapRequireBenchmarkApproval())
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

	require.Equal(t, "v-trimmed", ConfigVersion())
	require.Equal(t, "release", GinMode())
	require.Equal(t, "3000", ServerPort())
	require.Equal(t, "./logs-with-space", LogDir())
	require.Equal(t, "Asia/Shanghai", Timezone())
	require.Equal(t, "jwt-secret", JWTSecret())
	require.Equal(t, "admin-secret", AdminSecret())
	require.Equal(t, "dorm-task", DormTaskID())
	require.Equal(t, "dsn", SQLDSN())
	require.Equal(t, 10, SQLMaxIdleConns())
	require.Equal(t, 50, SQLMaxOpenConns())
	require.Equal(t, 1800, SQLMaxLifetime())
	require.Equal(t, "sys-key", SysPasswordEncryptKey())
	require.Equal(t, "redis://localhost:6379/15", RedisConnString())
	require.Equal(t, 10, RedisPoolSize())
	require.Equal(t, "http://proxy.local", ClientHTTPProxy())
	require.False(t, JwxtVpnEnabled())
	require.Equal(t, "electric-user", ElectricityUsername())
	require.Equal(t, "electric-pass", ElectricityPassword())
	require.Equal(t, "smtp.example.com", currentConfig.Mail.Host)
	require.Equal(t, 465, currentConfig.Mail.Port)
	require.Equal(t, "mailer", currentConfig.Mail.Username)
	require.Equal(t, "mail-pass", currentConfig.Mail.Password)
	require.Equal(t, "noreply@example.com", currentConfig.Mail.From)
	require.Equal(t, "Campus", currentConfig.Mail.FromName)
	require.Equal(t, 10, currentConfig.Mail.Timeout)
	require.Equal(t, 6, EmailVerifyCodeLength())
	require.Equal(t, 600*time.Second, EmailVerifyCodeTTL())
	require.Equal(t, 60*time.Second, EmailVerifySendGap())
	require.False(t, SchedulerEnabled())
	require.Equal(t, 10.0, AirThreshold())
	require.Equal(t, 5.0, RoomThreshold())
	require.Equal(t, 7, AutoDisableGradeDays())
	require.Equal(t, 15, AutoDisableElectricityDays())
	// rate limit 默认值
	rl := RateLimit()
	require.Equal(t, 5.0, rl.Auth.Rate)
	require.Equal(t, 10, rl.Auth.Burst)
	require.Equal(t, 30.0, rl.API.Rate)
	require.Equal(t, 60, rl.API.Burst)
	require.Equal(t, 20.0, rl.Public.Rate)
	require.Equal(t, 40, rl.Public.Burst)
	require.Equal(t, "wx-app-id", WeChatAppID())
	require.Equal(t, "wx-secret", WeChatAppSecret())
}
