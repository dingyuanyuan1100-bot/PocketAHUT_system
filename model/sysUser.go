package model

// SysUser 用户子系统绑定
type SysUser struct {
	UserID      string `gorm:"not null;index:idx_user_sys" json:"user_id"`
	SysCode     string `gorm:"size:32;not null;index:idx_user_sys" json:"sys_code"`
	Username    string `json:"username" gorm:"size:64;not null"` // 子系统用户名
	Password    string `json:"password" gorm:"not null" validate:"min=6,max=20"`
	CreatedAt   int    `json:"created_at" gorm:"autoCreateTime"`
	LastLoginAt int    `json:"last_login_at" gorm:"default:0"`
}

// GetSysUserByUserID 根据用户ID和系统代码获取系统用户
func GetSysUserByUserID(userID, sysCode string) (*SysUser, error) {
	var sysUser SysUser
	err := DB.Where("user_id = ? AND sys_code = ?", userID, sysCode).First(&sysUser).Error
	if err != nil {
		return nil, err
	}
	return &sysUser, nil
}

// CreateSysUser 创建系统用户绑定
func CreateSysUser(sysUser *SysUser) error {
	return DB.Create(sysUser).Error
}

// DeleteSysUser 删除系统用户绑定
func DeleteSysUser(userID, sysCode string) error {
	return DB.Where("user_id = ? AND sys_code = ?", userID, sysCode).Delete(&SysUser{}).Error
}

// ListSysUsersByUserID 获取用户绑定的所有系统
func ListSysUsersByUserID(userID string) ([]SysUser, error) {
	var sysUsers []SysUser
	err := DB.Where("user_id = ?", userID).Find(&sysUsers).Error
	if err != nil {
		return nil, err
	}
	return sysUsers, nil
}

// UpdateSysUser 更新系统用户绑定
func UpdateSysUser(sysUser *SysUser) error {
	return DB.Save(sysUser).Error
}
