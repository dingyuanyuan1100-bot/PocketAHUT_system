package model

// ========== 宿舍绑定模型 ==========

// DormBinding 用户宿舍绑定
type DormBinding struct {
	ID        int    `json:"id" gorm:"primarykey"`
	UserID    int    `json:"user_id" gorm:"not null;uniqueIndex;column:user_id"` // 用户ID
	Xiaoqu    string `json:"xiaoqu" gorm:"size:10;not null;column:xiaoqu"`       // 校区代码
	LdId      string `json:"ld_id" gorm:"size:20;not null;column:ld_id"`         // 楼栋ID
	RoomNo    string `json:"room_no" gorm:"size:10;not null;column:room_no"`     // 房间号（3位数字）
	CreatedAt int64  `json:"created_at" gorm:"autoCreateTime;column:created_at"`
	UpdatedAt int64  `json:"updated_at" gorm:"autoUpdateTime;column:updated_at"`
}

// GetDormBindingByUserID 根据用户ID获取宿舍绑定
func GetDormBindingByUserID(userID int) (*DormBinding, error) {
	var binding DormBinding
	err := db.Where("user_id = ?", userID).First(&binding).Error
	if err != nil {
		return nil, err
	}
	return &binding, nil
}

// CreateDormBinding 创建宿舍绑定
func CreateDormBinding(binding *DormBinding) error {
	return db.Create(binding).Error
}

// UpdateDormBinding 更新宿舍绑定
func UpdateDormBinding(binding *DormBinding) error {
	return db.Save(binding).Error
}

// DeleteDormBinding 删除宿舍绑定
func DeleteDormBinding(userID int) error {
	return db.Where("user_id = ?", userID).Delete(&DormBinding{}).Error
}
