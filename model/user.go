package model

import "gorm.io/gorm"

// ========== 数据库模型 ==========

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

// ========== 请求/响应结构体 ==========

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Password string `json:"password" binding:"required,min=6,max=20"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token    string  `json:"token"`
	UserInfo *UserVO `json:"user_info"`
}

// UserVO 用户视图对象
type UserVO struct {
	ID          int    `json:"id"`
	Username    string `json:"username"`
	StudentId   int    `json:"student_id"`
	WeChatId    string `json:"wechat_id"`
	CreatedAt   int64  `json:"created_at"`
	LastLoginAt int64  `json:"last_login_at"`
}

// BindRequest 绑定晚寝系统请求
type BindRequest struct {
	Account  string `json:"account" binding:"required"`
	Password string `json:"password" binding:"required"`
	SysCode  string `json:"sys_code" binding:"required"`
}

// UnbindRequest 取消绑定请求
type UnbindRequest struct {
	SysCode string `json:"sys_code" binding:"required"`
}

// CheckBindStatusRequest 检查绑定状态请求
type CheckBindStatusRequest struct {
	SysCode string `json:"sys_code" binding:"required"`
}

// ========== 数据库模型 ==========

// SysUserVO 子系统绑定视图对象
type SysUserVO struct {
	UserID      int    `json:"user_id"`
	SysCode     string `json:"sys_code"`
	Username    string `json:"username"` // 子系统用户名
	CreatedAt   int    `json:"created_at"`
	LastLoginAt int    `json:"last_login_at"`
}

// SysUser 用户子系统绑定
type SysUser struct {
	UserID      int    `gorm:"not null;index:idx_user_sys" json:"user_id"`
	SysCode     string `gorm:"size:32;not null;index:idx_user_sys" json:"sys_code"`
	Username    string `json:"username" gorm:"size:64;not null"` // 子系统用户名
	Password    string `json:"password" gorm:"not null" validate:"min=6,max=20"`
	CreatedAt   int    `json:"created_at" gorm:"autoCreateTime"`
	LastLoginAt int    `json:"last_login_at" gorm:"default:0"`
}
