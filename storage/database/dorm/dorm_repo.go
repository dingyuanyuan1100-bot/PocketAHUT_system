package dorm

import (
	"context"

	"gorm.io/gorm"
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

// UpsertDormBinding 按 user_id 唯一索引更新或插入宿舍绑定（避免先查后改的读放大）。
func (r DormRepo) UpsertDormBinding(ctx context.Context, binding *DormBinding) error {
	result := r.db.WithContext(ctx).Model(&DormBinding{}).
		Where("user_id = ?", binding.UserID).
		Updates(map[string]any{
			"xiaoqu": binding.Xiaoqu,
			"ld_id":  binding.LdId,
			"room_no": binding.RoomNo,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected > 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(binding).Error
}

// DeleteDormBinding 删除宿舍绑定
func (r DormRepo) DeleteDormBinding(ctx context.Context, userID int) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&DormBinding{}).Error
}
