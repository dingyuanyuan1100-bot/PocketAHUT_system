package config

import (
	"os"
	"path/filepath"
)

// GetConfig 返回当前已加载配置的副本。
// 必须在 Init() 调用之后使用。
func GetConfig() *Config {
	ensureInitialized()
	c := currentConfig
	return &c
}

// Init 初始化应用级环境配置。
//
// 从 TOML 文件加载配置，并确保日志目录存在。
func Init() error {
	if err := loadConfig(defaultConfigPath); err != nil {
		return err
	}

	// 确保日志目录存在，不存在则创建
	if currentConfig.App.LogDir != "" {
		absPath, err := filepath.Abs(currentConfig.App.LogDir)
		if err != nil {
			return err
		}
		if _, err := os.Stat(absPath); os.IsNotExist(err) {
			if err := os.MkdirAll(absPath, 0o775); err != nil {
				return err
			}
		}
	}

	return nil
}
