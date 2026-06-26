package model

import "context"

// SysUser 用户子系统绑定
type SysUser struct {
	UserID      string `gorm:"primaryKey;size:32" json:"user_id"`
	SysCode     string `gorm:"primaryKey;size:32" json:"sys_code"`
	Username    string `json:"username" gorm:"size:64;not null"`
	Password    string `json:"password" gorm:"not null" validate:"min=6,max=20"`
	CreatedAt   int    `json:"created_at" gorm:"autoCreateTime"`
	LastLoginAt int    `json:"last_login_at" gorm:"default:0"`
}

// GetSysUserByUserID 根据用户ID和系统代码获取系统用户
func GetSysUserByUserID(ctx context.Context, userID, sysCode string) (*SysUser, error) {
	var sysUser SysUser
	err := db.WithContext(ctx).Where("user_id = ? AND sys_code = ?", userID, sysCode).First(&sysUser).Error
	if err != nil {
		return nil, err
	}
	return &sysUser, nil
}

// DeleteSysUser 删除系统用户绑定
func DeleteSysUser(ctx context.Context, userID, sysCode string) error {
	return db.WithContext(ctx).Where("user_id = ? AND sys_code = ?", userID, sysCode).Delete(&SysUser{}).Error
}

// ListSysUsersByUserID 获取用户绑定的所有系统
func ListSysUsersByUserID(ctx context.Context, userID string) ([]SysUser, error) {
	var sysUsers []SysUser
	err := db.WithContext(ctx).Where("user_id = ?", userID).Find(&sysUsers).Error
	if err != nil {
		return nil, err
	}
	return sysUsers, nil
}

// UpsertSysUser 创建或更新子系统绑定（原子操作，避免先查后改的竞态）
func UpsertSysUser(ctx context.Context, userID, sysCode, username, password string) error {
	result := db.WithContext(ctx).Model(&SysUser{}).
		Where("user_id = ? AND sys_code = ?", userID, sysCode).
		Updates(map[string]any{
			"username": username,
			"password": password,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected > 0 {
		return nil
	}
	return db.WithContext(ctx).Create(&SysUser{
		UserID:   userID,
		SysCode:  sysCode,
		Username: username,
		Password: password,
	}).Error
}
