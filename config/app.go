package config

import "strconv"

// GetConfig 返回当前已加载的配置实例，供 DI 注入使用。
// 必须在 Init() 调用之后使用。
func GetConfig() *Config {
	ensureInitialized()
	return &currentConfig
}

// Init 初始化应用级环境配置。
//
// 确保 log 文件夹存在并可以正常读写，从 TOML 文件加载配置。
func Init() error {
	if err := loadConfig(defaultConfigPath); err != nil {
		return err
	}

	// 确保 log 文件夹存在且具备可读写权限，不存在时自动创建
	if err := EnsureDirReadableWritable(currentConfig.App.LogDir, 0o775); err != nil {
		return err
	}

	return nil
}

// Deprecated: 使用 GetConfig().App.GinMode 替代。
func GinMode() string {
	ensureInitialized()
	return currentConfig.App.GinMode
}

// Deprecated: 使用 strconv.Itoa(GetConfig().App.Port) 替代。
func ServerPort() string {
	ensureInitialized()
	return strconv.Itoa(currentConfig.App.Port)
}

// Deprecated: 使用 GetConfig().App.Debug 替代。
func DebugEnabled() bool {
	ensureInitialized()
	return currentConfig.App.Debug
}
