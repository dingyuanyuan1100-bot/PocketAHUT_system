package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/domye/campus/pkg/constants"
	"github.com/pelletier/go-toml/v2"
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
			JWTSecret:          "jwt-secret",
			AdminSecret:        "admin-secret",
			CredsEncryptionKey: "creds-key",
			RSAPrivateKey:      "-----BEGIN RSA PRIVATE KEY-----\ntest\n-----END RSA PRIVATE KEY-----",
		},
		Dorm: DormConfig{TaskID: "dorm-task", BasicAuth: "Basic test-provider-client"},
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
		EmailVerify: EmailVerifyConfig{
			CodeLength: 8,
			CodeTTL:    900,
			SendGap:    120,
		},
		Scheduler: SchedulerConfig{
			Enabled:       true,
			AirThreshold:  11.5,
			RoomThreshold: 6.5,
		},
		WeChat: WeChatConfig{
			AppID:     "wx-app-id",
			AppSecret: "wx-secret",
		},
		Dpai: DpaiConfig{BaseURL: "https://dpai.example.com"},
		Jwxt: JwxtConfig{SemesterStartDate: "2026-09-01"},
	}
}

// validateWithDefaults 复现 loadConfig 的顺序：先填默认值再校验。
func validateWithDefaults(cfg Config) error {
	applyDefaults(&cfg)
	return validateConfig(cfg)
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
	require.Equal(t, "Basic test-provider-client", cfg.Dorm.BasicAuth)
	require.Equal(t, "jwt-secret", cfg.Auth.JWTSecret)
	require.Equal(t, "admin-secret", cfg.Auth.AdminSecret)
}

func TestSetForTestingExposesClientAndServiceGetters(t *testing.T) {
	SetForTesting(fullTestConfig())
	cfg := GetConfig()

	require.Equal(t, "http://127.0.0.1:7890", cfg.Client.HTTPProxy)
	require.True(t, cfg.Client.JwxtVpnEnabled)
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
		Dorm: DormConfig{TaskID: "  dorm-task  ", BasicAuth: "  Basic test-provider-client  "},
		Database: DatabaseConfig{
			DSN:                   "  dsn  ",
			SysPasswordEncryptKey: "  sys-key  ",
		},
		Redis: RedisConfig{ConnString: "  redis://localhost:6379/15  "},
		Client: ClientConfig{
			HTTPProxy: "  http://proxy.local  ",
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
	require.Equal(t, "Basic test-provider-client", cfg.Dorm.BasicAuth)
	require.Equal(t, "dsn", cfg.Database.DSN)
	require.Equal(t, 10, cfg.Database.MaxIdleConns)
	require.Equal(t, 50, cfg.Database.MaxOpenConns)
	require.Equal(t, 1800, cfg.Database.MaxLifetime)
	require.Equal(t, "sys-key", cfg.Database.SysPasswordEncryptKey)
	require.Equal(t, "redis://localhost:6379/15", cfg.Redis.ConnString)
	require.Equal(t, 10, cfg.Redis.PoolSize)
	require.Equal(t, "http://proxy.local", cfg.Client.HTTPProxy)
	require.False(t, cfg.Client.JwxtVpnEnabled)
	require.Equal(t, 6, cfg.EmailVerify.CodeLength)
	require.Equal(t, 600*time.Second, time.Duration(cfg.EmailVerify.CodeTTL)*time.Second)
	require.Equal(t, 60*time.Second, time.Duration(cfg.EmailVerify.SendGap)*time.Second)
	require.False(t, cfg.Scheduler.Enabled)
	require.Equal(t, 10.0, cfg.Scheduler.AirThreshold)
	require.Equal(t, 5.0, cfg.Scheduler.RoomThreshold)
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

func TestValidateConfigRequiresDormBasicAuth(t *testing.T) {
	cfg := fullTestConfig()
	cfg.Dorm.BasicAuth = ""

	err := validateConfig(cfg)

	require.Error(t, err)
	require.Contains(t, err.Error(), "dorm.basic_auth")
}

// TestValidateConfigRequiresRSAPrivateKey RSA 私钥缺失时必须启动失败。
// 回归：缺失时 crypto.InitKeyPair 静默生成临时密钥，全部凭证解密失败，
// 且多实例各自持有不同密钥（间歇性失败），没有任何启动期信号。
func TestValidateConfigRequiresRSAPrivateKey(t *testing.T) {
	cfg := fullTestConfig()
	cfg.Auth.RSAPrivateKey = ""

	err := validateConfig(cfg)

	require.Error(t, err)
	require.Contains(t, err.Error(), "auth.rsa_private_key")
}

// TestValidateConfigAcceptsFullConfig 完整配置必须通过校验（保证必填/范围清单是可满足的）。
func TestValidateConfigAcceptsFullConfig(t *testing.T) {
	require.NoError(t, validateWithDefaults(fullTestConfig()))
}

// TestValidateConfigRequiresSecretFields 逐个清空必填项都必须启动失败。
// 这些项缺失时不会报错，只会静默降级：
// creds_encryption_key → 会话凭证明文落 Redis；semester_start_date → 周次静默算成 0；
// admin_secret → 管理后台静默锁死；wechat 两项 → 只在用户点登录时才报错。
func TestValidateConfigRequiresSecretFields(t *testing.T) {
	cases := []struct {
		name  string
		path  string
		clear func(*Config)
	}{
		{"凭证加密密钥", "auth.creds_encryption_key", func(c *Config) { c.Auth.CredsEncryptionKey = "" }},
		{"管理后台密钥", "auth.admin_secret", func(c *Config) { c.Auth.AdminSecret = "" }},
		{"教务开学日期", "jwxt.semester_start_date", func(c *Config) { c.Jwxt.SemesterStartDate = "" }},
		{"微信 AppID", "wechat.app_id", func(c *Config) { c.WeChat.AppID = "" }},
		{"微信 AppSecret", "wechat.app_secret", func(c *Config) { c.WeChat.AppSecret = "" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := fullTestConfig()
			tc.clear(&cfg)

			err := validateWithDefaults(cfg)

			require.Error(t, err)
			require.Contains(t, err.Error(), tc.path)
		})
	}
}

// TestValidateConfigRejectsNonPositiveRateLimit 限流桶非正值必须启动失败。
// 回归：负值会构造出 Allow() 恒 false 的令牌桶，表现为全站 429。
func TestValidateConfigRejectsNonPositiveRateLimit(t *testing.T) {
	cases := []struct {
		name  string
		path  string
		apply func(*Config)
	}{
		{"auth 负速率", "rate_limit.auth.rate", func(c *Config) { c.RateLimit.Auth.Rate = -1 }},
		{"auth 负突发", "rate_limit.auth.burst", func(c *Config) { c.RateLimit.Auth.Burst = -1 }},
		{"api 负速率", "rate_limit.api.rate", func(c *Config) { c.RateLimit.API.Rate = -1 }},
		{"public 负突发", "rate_limit.public.burst", func(c *Config) { c.RateLimit.Public.Burst = -1 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := fullTestConfig()
			tc.apply(&cfg)

			err := validateWithDefaults(cfg)

			require.Error(t, err)
			require.Contains(t, err.Error(), tc.path)
		})
	}
}

// TestValidateConfigRejectsNonPositiveChaoxingTimeout 负超时等于无超时，必须在启动期拦下。
func TestValidateConfigRejectsNonPositiveChaoxingTimeout(t *testing.T) {
	cfg := fullTestConfig()
	cfg.Chaoxing.Timeout = -1

	err := validateWithDefaults(cfg)

	require.Error(t, err)
	require.Contains(t, err.Error(), "chaoxing.timeout")
}

// TestValidateConfigRejectsInvalidSemesterStartDate 开学日期格式非法必须启动失败。
// 回归：格式错误时 WeekNumberByDate 返回 0，空教室查询会静默按「第 0 周」算。
func TestValidateConfigRejectsInvalidSemesterStartDate(t *testing.T) {
	cfg := fullTestConfig()
	cfg.Jwxt.SemesterStartDate = "2026/09/01"

	err := validateWithDefaults(cfg)

	require.Error(t, err)
	require.Contains(t, err.Error(), "jwxt.semester_start_date")
}

// TestValidateConfigRejectsExcessiveEmailCodeLength 验证码位数上界校验。
func TestValidateConfigRejectsExcessiveEmailCodeLength(t *testing.T) {
	cfg := fullTestConfig()
	cfg.EmailVerify.CodeLength = 64

	err := validateWithDefaults(cfg)

	require.Error(t, err)
	require.Contains(t, err.Error(), "email_verify.code_length")
}

// TestShippedConfigHasNoUnknownKeys 守护配置模板与本地配置不含未声明的键。
// 回归：toml 默认忽略未知键，[map]/[campus_map] 整段与 flush_interval 键名笔误
// 都被静默丢弃，写了不生效且零信号。
func TestShippedConfigHasNoUnknownKeys(t *testing.T) {
	// config.toml.example 是随仓库发布的模板（始终存在）；
	// config.toml 是部署方/开发者本地文件（gitignore），存在时才校验。
	for _, name := range []string{"config.toml.example", "config.toml"} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "configs", name))
			if errors.Is(err, os.ErrNotExist) && name != "config.toml.example" {
				t.Skip("本地配置不存在")
			}
			require.NoError(t, err)

			dec := toml.NewDecoder(bytes.NewReader(data))
			dec.DisallowUnknownFields()
			var cfg Config

			require.NoError(t, dec.Decode(&cfg), "%s 存在未声明的键（写了不生效）", name)
		})
	}
}

// TestShippedConfigVersionMatchesBinary 模板的 config_version 必须与程序要求一致。
// 回归：模板落后一个版本时，按 README 复制模板部署会直接启动失败。
func TestShippedConfigVersionMatchesBinary(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "configs", "config.toml.example"))
	require.NoError(t, err)

	var cfg Config
	require.NoError(t, toml.Unmarshal(data, &cfg))
	require.Equal(t, constants.ConfigVersion, cfg.App.ConfigVersion)
}

// TestExampleConfigDeclaresEveryRequiredKey 模板必须声明所有必填项（即使值为空）。
// 否则照模板部署的人拿到的是「缺少必须项」而不是「该填什么」。
func TestExampleConfigDeclaresEveryRequiredKey(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "configs", "config.toml.example"))
	require.NoError(t, err)

	var raw map[string]any
	require.NoError(t, toml.Unmarshal(data, &raw))
	var cfg Config
	require.NoError(t, toml.Unmarshal(data, &cfg))

	for _, path := range missingRequiredFields(cfg) {
		require.True(t, hasTomlPath(raw, path), "模板未声明必填项 %s", path)
	}
}

// hasTomlPath 判断 dotted path（如 auth.rsa_private_key）是否存在于解码后的 TOML 映射中。
func hasTomlPath(raw map[string]any, path string) bool {
	var cur any = raw
	for _, part := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return false
		}
		cur, ok = m[part]
		if !ok {
			return false
		}
	}
	return true
}

// TestDatabaseAutoMigrateDefaultsToEnabled 未配置 auto_migrate 时视为启用（保持既有行为）。
func TestDatabaseAutoMigrateDefaultsToEnabled(t *testing.T) {
	var cfg Config
	applyDefaults(&cfg)

	require.NotNil(t, cfg.Database.AutoMigrate)
	require.True(t, cfg.Database.AutoMigrateEnabled())
}

// TestDatabaseAutoMigrateCanBeDisabled 显式关闭后不得被默认值覆盖。
func TestDatabaseAutoMigrateCanBeDisabled(t *testing.T) {
	disabled := false
	cfg := Config{Database: DatabaseConfig{AutoMigrate: &disabled}}
	applyDefaults(&cfg)

	require.False(t, cfg.Database.AutoMigrateEnabled())
}

// TestTrustedProxiesNormalized 代理列表去空白并丢弃空项，全空视为未配置。
func TestTrustedProxiesNormalized(t *testing.T) {
	cfg := Config{App: AppConfig{TrustedProxies: []string{" 127.0.0.1/32 ", "", "  "}}}
	normalizeStringFields(&cfg)
	require.Equal(t, []string{"127.0.0.1/32"}, cfg.App.TrustedProxies)

	empty := Config{App: AppConfig{TrustedProxies: []string{"", " "}}}
	normalizeStringFields(&empty)
	require.Nil(t, empty.App.TrustedProxies)
}
