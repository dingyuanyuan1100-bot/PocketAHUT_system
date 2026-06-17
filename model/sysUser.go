package model

// SysUser 用户子系统绑定
type SysUser struct {
	UserID      string `gorm:"primaryKey;size:32" json:"user_id"`
	SysCode     string `gorm:"primaryKey;size:32" json:"sys_code"`
	Username    string `json:"username" gorm:"size:64;not null"` // 子系统用户名
	Password    string `json:"password" gorm:"not null" validate:"min=6,max=20"`
	CreatedAt   int    `json:"created_at" gorm:"autoCreateTime"`
	LastLoginAt int    `json:"last_login_at" gorm:"default:0"`
}

// GetSysUserByUserID 根据用户ID和系统代码获取系统用户
func GetSysUserByUserID(userID, sysCode string) (*SysUser, error) {
	var sysUser SysUser
	err := db.Where("user_id = ? AND sys_code = ?", userID, sysCode).First(&sysUser).Error
	if err != nil {
		return nil, err
	}
	return &sysUser, nil
}

// DeleteSysUser 删除系统用户绑定
func DeleteSysUser(userID, sysCode string) error {
	return db.Where("user_id = ? AND sys_code = ?", userID, sysCode).Delete(&SysUser{}).Error
}

// ListSysUsersByUserID 获取用户绑定的所有系统
func ListSysUsersByUserID(userID string) ([]SysUser, error) {
	var sysUsers []SysUser
	err := db.Where("user_id = ?", userID).Find(&sysUsers).Error
	if err != nil {
		return nil, err
	}
	return sysUsers, nil
}

// UpsertSysUser 创建或更新子系统绑定（原子操作，避免先查后改的竞态）
func UpsertSysUser(userID, sysCode, username, password string) error {
	result := db.Model(&SysUser{}).
		Where("user_id = ? AND sys_code = ?", userID, sysCode).
		Updates(map[string]any{
			"username": username,
			"password": password,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected > 0 {
		return nil // 已存在，更新成功
	}
	// 不存在，创建新记录
	return db.Create(&SysUser{
		UserID:   userID,
		SysCode:  sysCode,
		Username: username,
		Password: password,
	}).Error
}
