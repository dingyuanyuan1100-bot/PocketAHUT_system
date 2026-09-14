package dbutil

import (
	"errors"
	"strings"

	"gorm.io/gorm"
)

// ErrNotFound 单记录查询未命中。
//
// 它是仓储层「记录不存在」的唯一哨兵，由 FirstRecord 返回。
// 业务层一律用 IsNotFound 判定，因此无需 import ORM。
//
// 契约：凡是走 FirstRecord 的仓储，未命中一律返回本哨兵。
// 未经本包的裸 gorm.First 路径不会返回它——这类仓储应改用 FirstRecord，
// 否则「记录不存在」与「查询失败」无法区分。
var ErrNotFound = errors.New("dbutil: record not found")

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
// 只认本包的 ErrNotFound：仓储层统一走 FirstRecord 后，该判定只有一个来源。
// 裸 gorm.ErrRecordNotFound 刻意**不**命中——ORM 错误不得悄悄冒充业务语义，
// 否则真实查询故障会被上层当作 404。
func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound)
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
