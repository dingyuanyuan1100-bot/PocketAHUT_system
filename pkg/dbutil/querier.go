package dbutil

import "gorm.io/gorm"

// FirstRecord 通用单记录查询，封装 First + 错误处理样板。
// 调用方传入已构建好 Where/Joins 的 db 即可。
func FirstRecord[T any](db *gorm.DB) (*T, error) {
	var record T
	if err := db.First(&record).Error; err != nil {
		return nil, err
	}
	return &record, nil
}
