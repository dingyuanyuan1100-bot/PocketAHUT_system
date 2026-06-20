package config

import (
	"os"
	"path/filepath"
)

// EnsureDirReadableWritable 确保目录存在且具备可读写权限；若不存在则按指定权限创建。
func EnsureDirReadableWritable(path string, perm os.FileMode) error {
	if path == "" {
		return nil
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return os.MkdirAll(absPath, perm)
	} else if err != nil {
		return err
	}

	return os.Chmod(absPath, perm)
}