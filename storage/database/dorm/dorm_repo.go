package dorm

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type DormRepo struct {
	db *gorm.DB
}

func NewDormRepo(db *gorm.DB) *DormRepo {
	return &DormRepo{db: db}
}

// GetDormBindingByUserID 根据用户ID获取宿舍绑定
func (r DormRepo) GetDormBindingByUserID(ctx context.Context, userID int) (*DormBinding, error) {
	var binding DormBinding
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&binding).Error
	if err != nil {
		return nil, err
	}
	return &binding, nil
}

// UpsertDormBinding 按 user_id 唯一索引更新或插入宿舍绑定。
// 支持并发调用：冲突交由 PostgreSQL 原子处理。
func (r DormRepo) UpsertDormBinding(ctx context.Context, binding *DormBinding) error {
	return buildDormBindingUpsert(r.db.WithContext(ctx), *binding).Error
}

// buildDormBindingUpsert 使用独立 GORM 语句构造器，支持并发调用。
func buildDormBindingUpsert(db *gorm.DB, binding DormBinding) *gorm.DB {
	return db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"xiaoqu",
			"ld_id",
			"room_no",
			"updated_at",
		}),
	}).Create(&binding)
}

// DeleteDormBinding 删除宿舍绑定
func (r DormRepo) DeleteDormBinding(ctx context.Context, userID int) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&DormBinding{}).Error
}
