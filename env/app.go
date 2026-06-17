package env

import (
	"flag"
	"os"
	"path/filepath"
)

var (
	Port   = flag.Int("port", 3000, "监听端口")
	LogDir = flag.String("log-dir", "./logs", "指定日志目录")
)

func Init() error {
	flag.Parse()

	if *LogDir != "" {
		absPath, err := filepath.Abs(*LogDir)
		if err != nil {
			return err
		}
		if _, err := os.Stat(absPath); os.IsNotExist(err) {
			if err := os.Mkdir(absPath, 0777); err != nil {
				return err
			}
		}
		*LogDir = absPath
	}

	return nil
}

func GinMode() string {
	return String("GIN_MODE")
}

func ServerPort() string {
	return String("PORT")
}

func Version() string {
	return String("VERSION")
}

func DormTaskID() string {
	return String("DORM_TASK_ID")
}

func DebugEnabled() bool {
	return Bool("DEBUG")
}
