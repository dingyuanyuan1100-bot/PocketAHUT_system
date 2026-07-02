package mail

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

const defaultConfigPath = "configs/mail.toml"

// Account 邮件账号配置。
type Account struct {
	Name     string `toml:"name"`
	Weight   int    `toml:"weight"`
	Host     string `toml:"host"`
	Port     int    `toml:"port"`
	Username string `toml:"username"`
	Password string `toml:"password"`
	From     string `toml:"from"`
	FromName string `toml:"from_name"`
	UseTLS   bool   `toml:"use_tls"`
	Timeout  int    `toml:"timeout"`
}

// Config 邮件模块顶级配置。
type Config struct {
	Accounts []Account `toml:"accounts"`
}

// LoadConfig 从指定路径加载邮件配置。
// path 为空时使用默认路径 configs/mail.toml。
func LoadConfig(path string) (*Config, error) {
	if path == "" {
		path = defaultConfigPath
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("mail: 获取配置文件绝对路径失败: %w", err)
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("mail: 读取配置文件失败 [%s]: %w", absPath, err)
	}

	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("mail: 解析 TOML 配置失败 [%s]: %w", absPath, err)
	}

	applyDefaults(&cfg)
	if err := validateConfig(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func validateConfig(cfg *Config) error {
	if len(cfg.Accounts) == 0 {
		return fmt.Errorf("mail: 配置中至少需要一个 accounts 条目")
	}

	for i, a := range cfg.Accounts {
		if a.Name == "" {
			return fmt.Errorf("mail: accounts[%d] 缺少 name", i)
		}
		if a.Host == "" {
			return fmt.Errorf("mail: accounts[%d](%s) 缺少 host", i, a.Name)
		}
		if a.Port <= 0 {
			return fmt.Errorf("mail: accounts[%d](%s) 缺少 port", i, a.Name)
		}
		if a.Username == "" {
			return fmt.Errorf("mail: accounts[%d](%s) 缺少 username", i, a.Name)
		}
		if a.Password == "" {
			return fmt.Errorf("mail: accounts[%d](%s) 缺少 password", i, a.Name)
		}
		if a.From == "" {
			return fmt.Errorf("mail: accounts[%d](%s) 缺少 from", i, a.Name)
		}
	}
	return nil
}

func applyDefaults(cfg *Config) {
	for i := range cfg.Accounts {
		a := &cfg.Accounts[i]
		if a.Weight <= 0 {
			a.Weight = 1
		}
		if a.Port == 0 {
			a.Port = 465
		}
		if a.Timeout <= 0 {
			a.Timeout = 10
		}
	}
}
