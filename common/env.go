package common

import (
	"fmt"
	"os"
	"strconv"
)

func GetEnvOrDefault(env string, defaultValue int) int {
	if env == "" || os.Getenv(env) == "" {
		return defaultValue
	}
	num, err := strconv.Atoi(os.Getenv(env))
	if err != nil {
		SysError(fmt.Sprintf("解析%s失败: %s, 使用默认值: %d", env, err.Error(), defaultValue))
		return defaultValue
	}
	return num
}

// GetProxyURL 从环境变量 CLIENT_HTTP_PROXY 获取代理地址
// 若环境变量为空则返回空字符串，表示不启用代理
func GetProxyURL() string {
	return os.Getenv("CLIENT_HTTP_PROXY")
}
