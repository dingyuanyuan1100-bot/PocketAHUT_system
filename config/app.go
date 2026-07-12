package config

import (
	"strconv"
)

// GetConfig 返回当前已加载的配置实例，供 DI 注入使用。
// 必须在 Init() 调用之后使用。
func GetConfig() *Config {
	ensureInitialized()
	return &currentConfig
}

// Init 初始化应用级环境配置。
//
// 确保log文件夹存在并可以正常读写
// 从 TOML 文件加载配置
func Init() error {
	if err := loadConfig(defaultConfigPath); err != nil {
		return err
	}

	// 确保 log 文件夹存在且具备可读写权限，不存在时自动创建
	logDir := LogDir()
	if err := EnsureDirReadableWritable(logDir, 0o775); err != nil {
		return err
	}

	return nil
}

// GinMode 返回 Gin 运行模式。
func GinMode() string {
	ensureInitialized()
	return currentConfig.App.GinMode
}

// ServerPort 返回服务监听端口。
//
// 若未设置，则使用默认值 3000。
func ServerPort() string {
	ensureInitialized()
	return strconv.Itoa(currentConfig.App.Port)
}

// LogDir 返回日志目录。
//
// 目录的存在性检查与自动创建由 Init 负责。
func LogDir() string {
	ensureInitialized()
	return currentConfig.App.LogDir
}

// ConfigVersion 返回当前配置文件版本号。
func ConfigVersion() string {
	ensureInitialized()
	return currentConfig.App.ConfigVersion
}

// DormTaskID 返回晚寝签到任务 ID。
func DormTaskID() string {
	ensureInitialized()
	return currentConfig.Dorm.TaskID
}

// DebugEnabled 返回是否开启调试模式。
func DebugEnabled() bool {
	ensureInitialized()
	return currentConfig.App.Debug
}

// Timezone 返回系统时区。
//
// 默认值为 "Asia/Shanghai"。
func Timezone() string {
	ensureInitialized()
	return currentConfig.App.Timezone
}
