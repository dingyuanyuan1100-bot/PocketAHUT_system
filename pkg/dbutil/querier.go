package dbutil

import (
	"errors"
	"fmt"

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
// TODO(ponytail): 迁移完 internal/** 里遗留的 gorm.ErrRecordNotFound 判定后，
// 本哨兵可去掉对 gorm 的包装，彻底移除 application 层的 ORM 依赖。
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
