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

func String(key string) string {
	return os.Getenv(key)
}

func Bool(key string) bool {
	return os.Getenv(key) == "true"
}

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
