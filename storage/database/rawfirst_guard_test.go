package database

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// rawFirstAllowance 允许裸 gorm First 的显式豁免标记。
// 用法：在调用行结尾加注释 `// dbutil:allow-raw-first 理由`。
const rawFirstAllowance = "dbutil:allow-raw-first"

// repoRootFrom 从当前测试文件位置回溯到仓库根。
func repoRootFrom(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	require.NoError(t, err)
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

// TestNoRawFirstOutsideAllowance 固化 dbutil 契约：仓储的单记录查询必须走 dbutil.FirstRecord，
// 否则未命中返回裸 gorm.ErrRecordNotFound，而业务层一律用 dbutil.IsNotFound 判定
// （它刻意不认裸 ORM 哨兵），于是「记录不存在」会被误报成查询故障。
//
// 该约束此前只写在 dbutil 的注释里，实际被违反 3 处（notification 两处致 GET /notification/latest
// 返回 500、user_task_config 一处致删除已不存在的任务配置报「删除失败」）。
//
// 确实需要裸 First 的场景（例如事务内的「存在则更新、否则创建」分支判断）加豁免标记，理由留在行内供 review。
func TestNoRawFirstOutsideAllowance(t *testing.T) {
	root := repoRootFrom(t)
	var offenders []string

	err := filepath.WalkDir(filepath.Join(root, "storage", "database"), func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		body, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		for i, line := range strings.Split(string(body), "\n") {
			if !strings.Contains(line, ".First(") || strings.Contains(line, rawFirstAllowance) {
				continue
			}
			rel, _ := filepath.Rel(root, path)
			offenders = append(offenders, filepath.ToSlash(rel)+":"+strconv.Itoa(i+1))
		}
		return nil
	})
	require.NoError(t, err)
	require.Empty(t, offenders,
		"这些位置的单记录查询未经 dbutil.FirstRecord，未命中会返回裸 gorm.ErrRecordNotFound；"+
			"改用 dbutil.FirstRecord，或加 %q 豁免并写明理由", rawFirstAllowance)
}
