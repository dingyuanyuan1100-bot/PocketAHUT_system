package dbutil

import (
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// ErrNotFound 单记录查询未命中。
//
// 它包装 gorm.ErrRecordNotFound，因此两层判定同时成立：
//   - errors.Is(err, dbutil.ErrNotFound) —— 新调用点应使用这个，不依赖 ORM；
//   - errors.Is(err, gorm.ErrRecordNotFound) —— 既有调用点继续有效，无需一次性迁移。
//
// 契约：凡是走 FirstRecord 的仓储，未命中一律返回本哨兵。
// 未经本包的裸 gorm.First/FirstRecord 路径，errors.Is(err, ErrNotFound) 不成立——
// 这类仓储应改用 FirstRecord，否则「记录不存在」与「查询失败」无法区分。
//
// TODO(ponytail): 单记录查询已统一走 FirstRecord，internal/** 也不再有 gorm.ErrRecordNotFound 判定；
// 剩余障碍是各模块 *_test.go 仍用 gorm.ErrRecordNotFound 模拟未命中（14 个文件）。
// 那批替身改用 dbutil.ErrNotFound 后，即可收窄 IsNotFound，并去掉本哨兵对 gorm 的包装。
var ErrNotFound = fmt.Errorf("dbutil: record not found: %w", gorm.ErrRecordNotFound)

// FirstRecord 通用单记录查询，封装 First + 错误处理样板。
// 调用方传入已构建好 Where/Joins 的 db 即可。
// 未命中返回 ErrNotFound；其余错误原样返回。
func FirstRecord[T any](db *gorm.DB) (*T, error) {
	var record T
	if err := db.First(&record).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &record, nil
}

// IsNotFound 判断错误是否为「记录不存在」。
//
// 同时接受两个哨兵：ErrNotFound（FirstRecord 的契约）与 gorm.ErrRecordNotFound
// （历史裸 First/Take 路径）。业务层统一用本函数判定，从而不必 import ORM；
// 仓储侧仍应逐步迁移到 FirstRecord，让该判定只剩一个来源。
func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound) || errors.Is(err, gorm.ErrRecordNotFound)
}

// IsDuplicateKey 判断错误是否为唯一约束冲突。
//
// 先看 ORM 哨兵，再退回驱动错误文案（PostgreSQL 23505 / MySQL 1062 等）。
// 业务层用它判定冲突，从而不必 import ORM。
func IsDuplicateKey(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate") ||
		strings.Contains(msg, "unique constraint") ||
		strings.Contains(msg, "23505")
}
