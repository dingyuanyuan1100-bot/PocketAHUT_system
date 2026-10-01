package config

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/pelletier/go-toml/v2"
)

const defaultConfigPath = "configs/config.toml"

type Config struct {
	App         AppConfig         `toml:"app"`
	Auth        AuthConfig        `toml:"auth"`
	Dorm        DormConfig        `toml:"dorm"`
	Database    DatabaseConfig    `toml:"database"`
	Redis       RedisConfig       `toml:"redis"`
	Client      ClientConfig      `toml:"client"`
	Dpai        DpaiConfig        `toml:"dpai"`
	EmailVerify EmailVerifyConfig `toml:"email_verify"`
	Canteen     CanteenConfig     `toml:"canteen"`
	RateLimit   RateLimitConfig   `toml:"rate_limit"`
	Scheduler   SchedulerConfig   `toml:"scheduler"`
	WeChat      WeChatConfig      `toml:"wechat"`
	PerfMetrics PerfMetricsConfig `toml:"perf_metrics"`
	Chaoxing    ChaoxingConfig    `toml:"chaoxing"`
	Jwxt        JwxtConfig        `toml:"jwxt"`
}

type AppConfig struct {
	ConfigVersion string `toml:"config_version"`
	GinMode       string `toml:"gin_mode"`
	Port          int    `toml:"port"`
	LogDir        string `toml:"log_dir"`
	Debug         bool   `toml:"debug"`
	Timezone      string `toml:"timezone"`
	// TrustedProxies 可信反向代理 CIDR/IP 列表：X-Forwarded-For 仅当请求来自这些地址时才被采信。
	// 留空表示不信任任何代理（限流与审计 IP 取 TCP 对端地址）。
	TrustedProxies []string `toml:"trusted_proxies"`
}

type AuthConfig struct {
	JWTSecret          string `toml:"jwt_secret"`
	AdminSecret        string `toml:"admin_secret"`
	CredsEncryptionKey string `toml:"creds_encryption_key"`
	// RSAPrivateKey PEM 编码的 RSA 私钥，用于解密前端传来的凭证。
	// 留空则自动生成（开发环境，重启后密钥丢失）。
	RSAPrivateKey string `toml:"rsa_private_key"`
}

type DormConfig struct {
	TaskID    string `toml:"task_id"`
	BasicAuth string `toml:"basic_auth"`
}

// AutoMigrateEnabled 返回是否启用启动期 schema 自动迁移（未配置时视为启用，保持既有行为）。
func (c DatabaseConfig) AutoMigrateEnabled() bool {
	return c.AutoMigrate == nil || *c.AutoMigrate
}

type DatabaseConfig struct {
	DSN                   string `toml:"dsn"`
	MaxIdleConns          int    `toml:"max_idle_conns"`
	MaxOpenConns          int    `toml:"max_open_conns"`
	MaxLifetime           int    `toml:"max_lifetime"`
	SysPasswordEncryptKey string `toml:"sys_password_encrypt_key"`
	// AutoMigrate 是否在启动时执行 schema 自动迁移（默认 true，保持既有行为）。
	// 关闭后 DDL 由外部版本化迁移工具负责，进程不再做任何 schema 变更。
	AutoMigrate *bool `toml:"auto_migrate"`
}

type RedisConfig struct {
	ConnString string `toml:"conn_string"`
	PoolSize   int    `toml:"pool_size"`
}

type ClientConfig struct {
	HTTPProxy      string `toml:"http_proxy"`
	JwxtVpnEnabled bool   `toml:"jwxt_vpn_enabled"`
}

// DpaiConfig 安工小智（Dify 私有 App API）接入配置。
// access_token 与 app_id 均可留空：留空时自动发现（站点首页 302 → /ui/chat/<token>，
// 以及 authentication 返回 token 的 application_id），填写则显式覆盖。
//
// SystemPrompt 非空时会前置拼接进用户消息：上游 chat_message 没有 system 字段，
// 该应用也未声明可注入的输入变量，因此这是后端能影响提示词的唯一途径
// （代价：指令会出现在用户消息与历史记录里）。
type DpaiConfig struct {
	BaseURL      string `toml:"base_url"`
	AccessToken  string `toml:"access_token"`
	AppID        string `toml:"app_id"`
	SystemPrompt string `toml:"system_prompt"`
}

type WeChatConfig struct {
	AppID     string `toml:"app_id"`
	AppSecret string `toml:"app_secret"`
}

type EmailVerifyConfig struct {
	CodeLength int `toml:"code_length"`
	CodeTTL    int `toml:"code_ttl"`
	SendGap    int `toml:"send_gap"`
}

type SchedulerConfig struct {
	Enabled       bool    `toml:"enabled"`
	AirThreshold  float64 `toml:"air_threshold"`
	RoomThreshold float64 `toml:"room_threshold"`
}

// CanteenConfig 食堂缓存 TTL 配置（单位：秒）
type CanteenConfig struct {
	CacheTTLWindows    int `toml:"cache_ttl_windows"`
	CacheTTLCategories int `toml:"cache_ttl_categories"`
	CacheTTLDishes     int `toml:"cache_ttl_dishes"`
	CacheTTLCompare    int `toml:"cache_ttl_compare"`
}

// RateLimitConfig 限流配置
type RateLimitConfig struct {
	Auth   RateLimitBucketConfig `toml:"auth"`
	API    RateLimitBucketConfig `toml:"api"`
	Public RateLimitBucketConfig `toml:"public"`
}

// RateLimitBucketConfig 单个令牌桶参数
type RateLimitBucketConfig struct {
	Rate  float64 `toml:"rate"`  // 每秒允许的请求数
	Burst int     `toml:"burst"` // 令牌桶容量（允许的突发请求数）
}

// PerfMetricsConfig 性能监控配置
type PerfMetricsConfig struct {
	Enabled       *bool `toml:"enabled"`
	BucketMinutes int   `toml:"bucket_minutes"`
	FlushInterval int   `toml:"flush_interval_minutes"`
	RetentionDays int   `toml:"retention_days"`
}

// ChaoxingConfig 学习通配置
type ChaoxingConfig struct {
	Timeout int `toml:"timeout"` // HTTP 请求超时（秒），默认 60
}

// JwxtConfig 教务系统配置
type JwxtConfig struct {
	SemesterStartDate string `toml:"semester_start_date"` // 开学日期，格式 2006-01-02
}

var (
	currentConfig Config
	loadState     struct {
		sync.RWMutex
		loaded bool
	}
)

func markLoaded() {
	loadState.Lock()
	defer loadState.Unlock()
	loadState.loaded = true
}

func ensureInitialized() {
	loadState.RLock()
	loaded := loadState.loaded
	loadState.RUnlock()
	if !loaded {
		_, _ = fmt.Fprintf(os.Stderr, "[FATAL] 配置尚未初始化，config.Init() 在访问配置项目前必须被调用。\n")
		os.Exit(1)
	}
}

func loadConfig(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取配置文件失败[%s]: %w", path, err)
	}

	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("解析 TOML 配置失败[%s]: %w", path, err)
	}

	applyDefaults(&cfg)
	if err := validateConfig(cfg); err != nil {
		return err
	}

	currentConfig = cfg
	markLoaded()
	return nil
}

func validateConfig(cfg Config) error {
	if missing := missingRequiredFields(cfg); len(missing) > 0 {
		return fmt.Errorf("配置文件缺少必须项: %s", strings.Join(missing, ", "))
	}
	return validateConfigRanges(cfg)
}

// missingRequiredFields 返回所有为空值的必填配置项（toml 路径形式）。
func missingRequiredFields(cfg Config) []string {
	required := []struct {
		path  string
		value string
	}{
		{"app.config_version", cfg.App.ConfigVersion},
		{"auth.jwt_secret", cfg.Auth.JWTSecret},
		{"auth.admin_secret", cfg.Auth.AdminSecret},
		{"auth.creds_encryption_key", cfg.Auth.CredsEncryptionKey},
		{"auth.rsa_private_key", cfg.Auth.RSAPrivateKey},
		{"dorm.task_id", cfg.Dorm.TaskID},
		{"dorm.basic_auth", cfg.Dorm.BasicAuth},
		{"database.dsn", cfg.Database.DSN},
		{"database.sys_password_encrypt_key", cfg.Database.SysPasswordEncryptKey},
		{"dpai.base_url", cfg.Dpai.BaseURL},
		{"jwxt.semester_start_date", cfg.Jwxt.SemesterStartDate},
		{"wechat.app_id", cfg.WeChat.AppID},
		{"wechat.app_secret", cfg.WeChat.AppSecret},
	}
	var missing []string
	for _, item := range required {
		if item.value == "" {
			missing = append(missing, item.path)
		}
	}
	return missing
}

// maxEmailCodeLength 验证码位数上界：过长的验证码只会徒增内存与传输体积。
const maxEmailCodeLength = 12

// validateConfigRanges 校验各配置项的数值范围与格式。
func validateConfigRanges(cfg Config) error {
	if cfg.App.Port < 1 || cfg.App.Port > 65535 {
		return fmt.Errorf("配置项 app.port 超出有效范围: %d", cfg.App.Port)
	}
	if err := validateRateLimit(cfg.RateLimit); err != nil {
		return err
	}
	if cfg.Chaoxing.Timeout <= 0 {
		return fmt.Errorf("配置项 chaoxing.timeout 必须大于 0（负值等价于无超时）: %d", cfg.Chaoxing.Timeout)
	}
	if cfg.EmailVerify.CodeLength > maxEmailCodeLength {
		return fmt.Errorf("配置项 email_verify.code_length 超出有效范围（1-%d）: %d", maxEmailCodeLength, cfg.EmailVerify.CodeLength)
	}
	// 格式非法时 timeutil.WeekNumberByDate 返回 0，空教室查询会静默按「第 0 周」计算。
	if _, err := time.Parse("2006-01-02", cfg.Jwxt.SemesterStartDate); err != nil {
		return fmt.Errorf("配置项 jwxt.semester_start_date 必须是 2006-01-02 格式: %w", err)
	}
	return validateConfigNumbers(cfg)
}

// validateRateLimit 校验三个令牌桶的取值范围。
// 非正值会被 rate.NewLimiter 构造成「永不放行」的桶，表现为全站 429，必须启动期拦下。
func validateRateLimit(rl RateLimitConfig) error {
	buckets := []struct {
		path   string
		bucket RateLimitBucketConfig
	}{
		{"rate_limit.auth", rl.Auth},
		{"rate_limit.api", rl.API},
		{"rate_limit.public", rl.Public},
	}
	for _, b := range buckets {
		if b.bucket.Rate <= 0 {
			return fmt.Errorf("配置项 %s.rate 必须大于 0: %v", b.path, b.bucket.Rate)
		}
		if b.bucket.Burst <= 0 {
			return fmt.Errorf("配置项 %s.burst 必须大于 0: %d", b.path, b.bucket.Burst)
		}
	}
	return nil
}

// validateConfigNumbers 校验数值型配置项的正负与范围。
func validateConfigNumbers(cfg Config) error {
	// 非负即可的配置项
	nonNegative := []struct {
		path  string
		value int
	}{
		{"database.max_idle_conns", cfg.Database.MaxIdleConns},
		{"database.max_open_conns", cfg.Database.MaxOpenConns},
		{"database.max_lifetime", cfg.Database.MaxLifetime},
		{"redis.pool_size", cfg.Redis.PoolSize},
	}
	for _, item := range nonNegative {
		if item.value < 0 {
			return fmt.Errorf("配置项 %s 不能小于 0", item.path)
		}
	}

	// 必须为正的配置项
	positive := []struct {
		path  string
		value int
	}{
		{"email_verify.code_length", cfg.EmailVerify.CodeLength},
		{"email_verify.code_ttl", cfg.EmailVerify.CodeTTL},
		{"email_verify.send_gap", cfg.EmailVerify.SendGap},
	}
	for _, item := range positive {
		if item.value <= 0 {
			return fmt.Errorf("配置项 %s 必须大于 0", item.path)
		}
	}
	return nil
}
