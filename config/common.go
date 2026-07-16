package config

import (
	"fmt"
	"os"
	"strings"
	"sync"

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
	Electricity ElectricityConfig `toml:"electricity"`
	Mail        MailConfig        `toml:"mail"`
	EmailVerify EmailVerifyConfig `toml:"email_verify"`
	RateLimit   RateLimitConfig   `toml:"rate_limit"`
	Scheduler   SchedulerConfig   `toml:"scheduler"`
	WeChat      WeChatConfig      `toml:"wechat"`
	CampusMap   CampusMapConfig   `toml:"campus_map"`
}

type AppConfig struct {
	ConfigVersion string `toml:"config_version"`
	GinMode       string `toml:"gin_mode"`
	Port          int    `toml:"port"`
	LogDir        string `toml:"log_dir"`
	Debug         bool   `toml:"debug"`
	Timezone      string `toml:"timezone"`
}

type AuthConfig struct {
	JWTSecret   string `toml:"jwt_secret"`
	AdminSecret string `toml:"admin_secret"`
}

type DormConfig struct {
	TaskID string `toml:"task_id"`
}

type DatabaseConfig struct {
	DSN                   string `toml:"dsn"`
	MaxIdleConns          int    `toml:"max_idle_conns"`
	MaxOpenConns          int    `toml:"max_open_conns"`
	MaxLifetime           int    `toml:"max_lifetime"`
	SysPasswordEncryptKey string `toml:"sys_password_encrypt_key"`
}

type RedisConfig struct {
	ConnString string `toml:"conn_string"`
	PoolSize   int    `toml:"pool_size"`
}

type ClientConfig struct {
	HTTPProxy      string `toml:"http_proxy"`
	JwxtVpnEnabled bool   `toml:"jwxt_vpn_enabled"`
}

type ElectricityConfig struct {
	Username string `toml:"username"`
	Password string `toml:"password"`
}

type WeChatConfig struct {
	AppID     string `toml:"app_id"`
	AppSecret string `toml:"app_secret"`
}

// CampusMapConfig 校园地图、上传目录与路线引擎配置。
// RouteEngine 支持 disabled/tencent/astar；腾讯基准测试门禁默认关闭，可在上线前按需开启。
type CampusMapConfig struct {
	RouteEngine              string `toml:"route_engine"`
	TencentKey               string `toml:"tencent_key"`
	TencentSecret            string `toml:"tencent_secret"`
	RequireBenchmarkApproval bool   `toml:"require_benchmark_approval"`
	UploadDir                string `toml:"upload_dir"`
	PublicBaseURL            string `toml:"public_base_url"`
	PlaceImageMaxMB          int64  `toml:"place_image_max_mb"`
	OverlayImageMaxMB        int64  `toml:"overlay_image_max_mb"`
}

type MailConfig struct {
	Host     string `toml:"host"`
	Port     int    `toml:"port"`
	Username string `toml:"username"`
	Password string `toml:"password"`
	From     string `toml:"from"`
	FromName string `toml:"from_name"`
	UseTLS   bool   `toml:"use_tls"`
	Timeout  int    `toml:"timeout"`
}

type EmailVerifyConfig struct {
	CodeLength int `toml:"code_length"`
	CodeTTL    int `toml:"code_ttl"`
	SendGap    int `toml:"send_gap"`
}

type SchedulerConfig struct {
	Enabled                    bool    `toml:"enabled"`
	AirThreshold               float64 `toml:"air_threshold"`
	RoomThreshold              float64 `toml:"room_threshold"`
	AutoDisableGradeDays       int     `toml:"auto_disable_grade_days"`
	AutoDisableElectricityDays int     `toml:"auto_disable_electricity_days"`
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
	var missing []string

	if cfg.App.ConfigVersion == "" {
		missing = append(missing, "app.config_version")
	}
	if cfg.Auth.JWTSecret == "" {
		missing = append(missing, "auth.jwt_secret")
	}
	if cfg.Dorm.TaskID == "" {
		missing = append(missing, "dorm.task_id")
	}
	if cfg.Database.DSN == "" {
		missing = append(missing, "database.dsn")
	}
	if cfg.Electricity.Username == "" {
		missing = append(missing, "electricity.username")
	}
	if cfg.Electricity.Password == "" {
		missing = append(missing, "electricity.password")
	}
	if cfg.Database.SysPasswordEncryptKey == "" {
		missing = append(missing, "database.sys_password_encrypt_key")
	}

	if len(missing) > 0 {
		return fmt.Errorf("配置文件缺少必须项: %s", strings.Join(missing, ", "))
	}

	if cfg.App.Port < 1 || cfg.App.Port > 65535 {
		return fmt.Errorf("配置项 app.port 超出有效范围: %d", cfg.App.Port)
	}

	if cfg.Database.MaxIdleConns < 0 {
		return fmt.Errorf("配置项 database.max_idle_conns 不能小于 0")
	}
	if cfg.Database.MaxOpenConns < 0 {
		return fmt.Errorf("配置项 database.max_open_conns 不能小于 0")
	}
	if cfg.Database.MaxLifetime < 0 {
		return fmt.Errorf("配置项 database.max_lifetime 不能小于 0")
	}
	if cfg.Redis.PoolSize < 0 {
		return fmt.Errorf("配置项 redis.pool_size 不能小于 0")
	}
	if cfg.EmailVerify.CodeLength <= 0 {
		return fmt.Errorf("配置项 email_verify.code_length 必须大于 0")
	}
	if cfg.EmailVerify.CodeTTL <= 0 {
		return fmt.Errorf("配置项 email_verify.code_ttl 必须大于 0")
	}
	if cfg.EmailVerify.SendGap <= 0 {
		return fmt.Errorf("配置项 email_verify.send_gap 必须大于 0")
	}
	switch cfg.CampusMap.RouteEngine {
	case "disabled", "tencent", "astar":
	default:
		return fmt.Errorf("配置项 campus_map.route_engine 仅支持 disabled/tencent/astar")
	}
	if cfg.CampusMap.RouteEngine == "tencent" && cfg.CampusMap.TencentKey == "" {
		return fmt.Errorf("启用腾讯路线时必须配置 campus_map.tencent_key 或环境变量 CAMPUS_MAP_TENCENT_KEY")
	}
	if cfg.CampusMap.PlaceImageMaxMB <= 0 || cfg.CampusMap.OverlayImageMaxMB <= 0 {
		return fmt.Errorf("配置项 campus_map 图片大小限制必须大于 0")
	}

	return nil
}
