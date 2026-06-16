package common

import (
	"flag"
	"os"
	"path/filepath"
)

var (
	Port   = flag.Int("port", 3000, "监听端口")
	LogDir = flag.String("log-dir", "./logs", "指定日志目录")
)

// 电费系统公共账号（从环境变量读取）
var (
	ElectricityUsername string
	ElectricityPassword string
)

func InitEnv() {
	flag.Parse()

	envVersion := os.Getenv("VERSION")
	if envVersion != "" {
		Version = envVersion
	}

	envDormTaskID := os.Getenv("DORM_TASK_ID")
	if envDormTaskID != "" {
		DormTaskID = envDormTaskID
	}

	if *LogDir != "" {
		var err error
		*LogDir, err = filepath.Abs(*LogDir)
		if err != nil {
			FatalLog("日志目录路径解析失败: " + err.Error())
		}
		if _, err := os.Stat(*LogDir); os.IsNotExist(err) {
			err = os.Mkdir(*LogDir, 0777)
			if err != nil {
				FatalLog("创建日志目录失败: " + err.Error())
			}
		}
	}

	// 从 constants.go 初始化以前使用环境变量的变量
	DebugEnabled = os.Getenv("DEBUG") == "true"

	// 读取电费系统公共账号
	ElectricityUsername = os.Getenv("ELECTRICITY_USERNAME")
	ElectricityPassword = os.Getenv("ELECTRICITY_PASSWORD")
}
