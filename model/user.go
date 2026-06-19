package model

import "gorm.io/gorm"

// ========== 数据库模型 ==========

type User struct {
	ID          int            `json:"id" gorm:"primarykey"`
	StudentId   string         `json:"student_id" gorm:"column:student_id"`
	Username    string         `json:"username" gorm:"unique;index" validate:"max=20"`
	Password    string         `json:"password" gorm:"not null;" validate:"min=6,max=20"`
	WeChatId    string         `json:"wechat_id" gorm:"column:wechat_id;index"`
	QQNumber    string         `json:"qq_number" gorm:"column:qq_number;default:''"`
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

// CreateUser 创建用户
func CreateUser(user *User) error {
	return db.Create(user).Error
}

// GetUserByUsername 根据用户名查询用户
func GetUserByUsername(username string) (*User, error) {
	var user User
	err := db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByID 根据 ID 查询用户
func GetUserByID(id string) (*User, error) {
	var user User
	err := db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateLastLoginTime 更新最后登录时间
func UpdateLastLoginTime(userID int, lastLoginAt int64) error {
	return db.Model(&User{}).Where("id = ?", userID).Update("last_login_at", lastLoginAt).Error
}

// GetUserByWeChatID 根据微信 openid 查询用户
func GetUserByWeChatID(wechatID string) (*User, error) {
	var user User
	err := db.Where("wechat_id = ?", wechatID).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUserWeChatID 更新用户的微信 openid
func UpdateUserWeChatID(userID int, wechatID string) error {
	return db.Model(&User{}).Where("id = ?", userID).Update("wechat_id", wechatID).Error
}

// UpdateUserQQNumber 更新用户的 QQ 号
func UpdateUserQQNumber(userID int, qqNumber string) error {
	return db.Model(&User{}).Where("id = ?", userID).Update("qq_number", qqNumber).Error
}

// UpdateUserUsername 更新用户用户名
func UpdateUserUsername(userID int, username string) error {
	return db.Model(&User{}).Where("id = ?", userID).Update("username", username).Error
}

// UpdateUserPassword 更新用户密码
func UpdateUserPassword(userID int, hashedPassword string) error {
	return db.Model(&User{}).Where("id = ?", userID).Update("password", hashedPassword).Error
}
