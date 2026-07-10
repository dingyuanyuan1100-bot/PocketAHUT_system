package dorm

import (
	"context"

	"gorm.io/gorm"
)

type DormRepo struct {
	db *gorm.DB
}

var Default DormRepo

func SetDB(db *gorm.DB) {
	Default = *newDormRepo(db)
}

func newDormRepo(db *gorm.DB) *DormRepo {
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

// CreateDormBinding 创建宿舍绑定
func (r DormRepo) CreateDormBinding(ctx context.Context, binding *DormBinding) error {
	return r.db.WithContext(ctx).Create(binding).Error
}

// UpdateDormBinding 更新宿舍绑定
func (r DormRepo) UpdateDormBinding(ctx context.Context, binding *DormBinding) error {
	return r.db.WithContext(ctx).Save(binding).Error
}

// DeleteDormBinding 删除宿舍绑定
func (r DormRepo) DeleteDormBinding(ctx context.Context, userID int) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&DormBinding{}).Error
}
