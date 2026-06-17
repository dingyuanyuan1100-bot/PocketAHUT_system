package env

import (
	"fmt"
	"strconv"
)

// Init 初始化应用级环境配置。
//
// - 确保log文件夹存在并可以正常读写
// - 从.env加载环境变量
func Init() error {
	LoadDotEnv()

	// 确保 log 文件夹存在且具备可读写权限，不存在时自动创建
	logDir := LogDir()
	if err := EnsureDirReadableWritable(logDir, 0775); err != nil {
		return err
	}

	return nil
}

// GinMode 返回 Gin 运行模式。
//
// 对应环境变量 GIN_MODE。
// 默认值为 `release`
func GinMode() string {
	return StringOrDefault("GIN_MODE", "release")
}

// ServerPort 返回服务监听端口。
//
// 对应环境变量 PORT。
// 若未设置，则使用默认值 3000。
// 若值无法解析为整数，或超出有效端口范围 1-65535，则输出警告并回退到默认值 3000。
func ServerPort() string {
	const defaultPort = "3000"
	port := StringOrDefault("PORT", defaultPort)
	portInt, err := strconv.Atoi(port)
	if err != nil {
		fmt.Printf("[WARN] 解析环境变量 PORT 失败: %s, 使用默认值: %s\n", err.Error(), defaultPort)
		return defaultPort
	}
	if portInt < 1 || portInt > 65535 {
		fmt.Printf("[WARN] 环境变量 PORT 超出有效范围: %d, 使用默认值: %s\n", portInt, defaultPort)
		return defaultPort
	}
	return port
}

// LogDir 返回日志目录。
//
// 对应环境变量 LOG_DIR。
// 若未设置，则使用默认值 ./logs。
// 目录的存在性检查与自动创建由 Init 负责。
func LogDir() string {
	return StringOrDefault("LOG_DIR", "./logs")
}

// EnvVersion 返回配置版本号。
//
// 对应环境变量 ENV_CONFIG_VERSION。
// 自提交 11cae6a5f62a5b73310d3885d23f606d5b72af9e 以来先配置为 true 方便固定版本格式
func EnvVersion() string {
	return String("ENV_CONFIG_VERSION", true)
}

// DormTaskID 返回晚寝签到任务 ID。
//
// 对应环境变量 DORM_TASK_ID。
// 若未设置，则由调用方决定是否保留现有默认值。
func DormTaskID() string {
	return String("DORM_TASK_ID", true)
}

// DebugEnabled 返回是否开启调试模式。
//
// 对应环境变量 DEBUG。
// 仅当值严格等于字符串 true 时返回 true，其余情况均返回 false。
func DebugEnabled() bool {
	return Bool("DEBUG")
}
