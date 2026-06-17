package env

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Load 加载项目根目录下的 .env 文件。
// 返回值 loaded 表示是否成功加载到该文件；若文件不存在则返回 false, nil。
func LoadDotEnv() (loaded bool, err error) {
	err = godotenv.Load(".env")
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// 以 string 字符串类型 从环境变量读取配置
//
// 如果 necessary 设置为 true ，在找不到变量的时候将会panic
func String(key string, necessary bool) string {
	val := os.Getenv(key)
	if necessary == true {
		if val == "" {
			panic("必须的环境变量" + key + "没有被设置")
		}
		
	}
	return val

}

// 以 bool 布尔类型 从环境变量读取配置
//
// 当且仅当环境变量的值为 `true` 或 `TRUE` 时为真
func Bool(key string) bool {
	val := os.Getenv(key)
	if val == "true" || val == "TRUE" {
		return true
	}
	return false
}

// 以 int 整数类型 从环境变量读取配置 可配置默认值
func IntOrDefault(key string, defaultValue int) int {
	if key == "" || os.Getenv(key) == "" {
		return defaultValue
	}
	num, err := strconv.Atoi(os.Getenv(key))
	if err != nil {
		fmt.Printf("[WARN] 解析环境变量 %s 失败: %s, 使用默认值: %d\n", key, err.Error(), defaultValue)
		return defaultValue
	}
	return num
}

// 以 string 字符串类型 从环境变量读取配置 可配置默认值
func StringOrDefault(key string, defaultValue string) string {
	val := os.Getenv(key)
	if key == "" || val == "" {
		return defaultValue
	}
	return val
}
