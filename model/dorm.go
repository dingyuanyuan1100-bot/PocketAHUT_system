package model

import "context"

type DormBinding struct {
	ID        int    `json:"id" gorm:"primarykey"`
	UserID    int    `json:"user_id" gorm:"not null;uniqueIndex;column:user_id"`
	Xiaoqu    string `json:"xiaoqu" gorm:"size:10;not null;column:xiaoqu"`
	LdId      string `json:"ld_id" gorm:"size:20;not null;column:ld_id"`
	RoomNo    string `json:"room_no" gorm:"size:10;not null;column:room_no"`
	CreatedAt int64  `json:"created_at" gorm:"autoCreateTime;column:created_at"`
	UpdatedAt int64  `json:"updated_at" gorm:"autoUpdateTime;column:updated_at"`
}

// GetDormBindingByUserID 根据用户ID获取宿舍绑定
func GetDormBindingByUserID(ctx context.Context, userID int) (*DormBinding, error) {
	var binding DormBinding
	err := db.WithContext(ctx).Where("user_id = ?", userID).First(&binding).Error
	if err != nil {
		return nil, err
	}
	return &binding, nil
}

// CreateDormBinding 创建宿舍绑定
func CreateDormBinding(ctx context.Context, binding *DormBinding) error {
	return db.WithContext(ctx).Create(binding).Error
}

// UpdateDormBinding 更新宿舍绑定
func UpdateDormBinding(ctx context.Context, binding *DormBinding) error {
	return db.WithContext(ctx).Save(binding).Error
}

// DeleteDormBinding 删除宿舍绑定
func DeleteDormBinding(ctx context.Context, userID int) error {
	return db.WithContext(ctx).Where("user_id = ?", userID).Delete(&DormBinding{}).Error
}
