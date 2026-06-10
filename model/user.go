package model

import "gorm.io/gorm"

// ========== 数据库模型 ==========

type User struct {
	ID          int            `json:"id" gorm:"primarykey"`
	StudentId   string         `json:"student_id"`
	Username    string         `json:"username" gorm:"unique;index" validate:"max=20"`
	Password    string         `json:"password" gorm:"not null;" validate:"min=6,max=20"`
	WeChatId    string         `json:"wechat_id" gorm:"column:wechat_id;index"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`
	CreatedAt   int64          `json:"created_at" gorm:"autoCreateTime;column:created_at"`
	LastLoginAt int64          `json:"last_login_at" gorm:"default:0;column:last_login_at"`
}

// ========== 数据库模型 ==========

// SysUserVO 子系统绑定视图对象
type SysUserVO struct {
	UserID      string `json:"user_id"`
	SysCode     string `json:"sys_code"`
	Username    string `json:"username"` // 子系统用户名
	CreatedAt   int    `json:"created_at"`
	LastLoginAt int    `json:"last_login_at"`
}

// SysUser 用户子系统绑定
type SysUser struct {
	UserID      string `gorm:"not null;index:idx_user_sys" json:"user_id"`
	SysCode     string `gorm:"size:32;not null;index:idx_user_sys" json:"sys_code"`
	Username    string `json:"username" gorm:"size:64;not null"` // 子系统用户名
	Password    string `json:"password" gorm:"not null" validate:"min=6,max=20"`
	CreatedAt   int    `json:"created_at" gorm:"autoCreateTime"`
	LastLoginAt int    `json:"last_login_at" gorm:"default:0"`
}

// CreateUser 创建用户
func CreateUser(user *User) error {
	return DB.Create(user).Error
}

// GetUserByUsername 根据用户名查询用户
func GetUserByUsername(username string) (*User, error) {
	var user User
	err := DB.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByID 根据 ID 查询用户
func GetUserByID(id string) (*User, error) {
	var user User
	err := DB.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateLastLoginTime 更新最后登录时间
func UpdateLastLoginTime(userID int, lastLoginAt int64) error {
	return DB.Model(&User{}).Where("id = ?", userID).Update("last_login_at", lastLoginAt).Error
}

// UserExists 检查用户名是否存在
func UserExists(username string) (bool, error) {
	var count int64
	err := DB.Model(&User{}).Where("username = ?", username).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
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

// GetUserByWeChatID 根据微信 openid 查询用户
func GetUserByWeChatID(wechatID string) (*User, error) {
	var user User
	err := DB.Where("wechat_id = ?", wechatID).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUserWeChatID 更新用户的微信 openid
func UpdateUserWeChatID(userID int, wechatID string) error {
	return DB.Model(&User{}).Where("id = ?", userID).Update("wechat_id", wechatID).Error
}
