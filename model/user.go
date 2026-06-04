package model

import "gorm.io/gorm"

type User struct {
	ID          int            `json:"id" gorm:"primarykey"`
	StudentId   int            `json:"student_id"`
	Username    string         `json:"username" gorm:"unique;index" validate:"max=20"`
	Password    string         `json:"password" gorm:"not null;" validate:"min=6,max=20"`
	WeChatId    string         `json:"wechat_id" gorm:"column:wechat_id;index"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`
	CreatedAt   int64          `json:"created_at" gorm:"autoCreateTime;column:created_at"`
	LastLoginAt int64          `json:"last_login_at" gorm:"default:0;column:last_login_at"`
}

// 用户子系统密码
type SysUser struct {
	UserID      int    `gorm:"not null;index:idx_user_sys" json:"user_id"`
	SysCode     string `gorm:"size:32;not null;index:idx_user_sys" json:"sys_code"`
	Username    string `json:"username" gorm:"size:64;not null"` // 子系统用户名
	Password    string `json:"password" gorm:"not null" validate:"min=6,max=20"`
	CreatedAt   int    `json:"created_at" gorm:"autoCreateTime"`
	LastLoginAt int    `json:"last_login_at" gorm:"default:0"`
}
