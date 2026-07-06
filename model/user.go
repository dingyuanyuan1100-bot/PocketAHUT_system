package model

import (
	"context"

	"gorm.io/gorm"
)

type User struct {
	ID          int            `json:"id" gorm:"primarykey"`
	StudentId   *string        `json:"student_id" gorm:"column:student_id"`
	Username    string         `json:"username" gorm:"unique;index;not null" validate:"max=20"`
	Password    *string        `json:"password" gorm:"column:password"`
	WeChatId    *string        `json:"wechat_id" gorm:"column:wechat_id;index"`
	QQNumber    *string        `json:"qq_number" gorm:"column:qq_number"`
	Email       *string        `json:"email" gorm:"column:email;type:varchar(255);uniqueIndex;"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`
	CreatedAt   int64          `json:"created_at" gorm:"not null;autoCreateTime;column:created_at"`
	LastLoginAt int64          `json:"last_login_at" gorm:"not null;default:0;column:last_login_at"`
}

// SysUserVO 子系统绑定视图对象
type SysUserVO struct {
	UserID      string `json:"user_id"`
	SysCode     string `json:"sys_code"`
	Username    string `json:"username"`
	CreatedAt   int    `json:"created_at"`
	LastLoginAt int    `json:"last_login_at"`
}

// CreateUser 创建用户
func CreateUser(ctx context.Context, user *User) error {
	return db.WithContext(ctx).Create(user).Error
}

// GetUserByUsername 根据用户名查询用户
func GetUserByUsername(ctx context.Context, username string) (*User, error) {
	var user User
	err := db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByID 根据 ID 查询用户
func GetUserByID(ctx context.Context, id string) (*User, error) {
	var user User
	err := db.WithContext(ctx).First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUsersByIDs 批量查询用户，返回 map[int]*User
func GetUsersByIDs(ctx context.Context, ids []int) (map[int]*User, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var users []User
	if err := db.WithContext(ctx).Where("id IN ?", ids).Find(&users).Error; err != nil {
		return nil, err
	}
	userMap := make(map[int]*User, len(users))
	for i := range users {
		userMap[users[i].ID] = &users[i]
	}
	return userMap, nil
}

// GetUserByEmail 根据 电子邮箱 查询用户
func GetUserByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	err := db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateLastLoginTime 更新最后登录时间
func UpdateLastLoginTime(ctx context.Context, userID int, lastLoginAt int64) error {
	return db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("last_login_at", lastLoginAt).Error
}

// GetUserByWeChatID 根据微信 openid 查询用户
func GetUserByWeChatID(ctx context.Context, wechatID string) (*User, error) {
	var user User
	err := db.WithContext(ctx).Where("wechat_id = ?", wechatID).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUserWeChatID 更新用户的微信 openid
func UpdateUserWeChatID(ctx context.Context, userID int, wechatID *string) error {
	return db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("wechat_id", wechatID).Error
}

// UpdateUserQQNumber 更新用户的 QQ 号
func UpdateUserQQNumber(ctx context.Context, userID int, qqNumber *string) error {
	return db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("qq_number", qqNumber).Error
}

// UpdateUserUsername 更新用户用户名
func UpdateUserUsername(ctx context.Context, userID int, username string) error {
	return db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("username", username).Error
}

// UpdateUserPassword 更新用户密码
func UpdateUserPassword(ctx context.Context, userID int, hashedPassword string) error {
	return db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("password", hashedPassword).Error
}

// UpdateUserEmail 更新用户邮箱
func UpdateUserEmail(ctx context.Context, userID int, email *string) error {
	return db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("email", email).Error
}
