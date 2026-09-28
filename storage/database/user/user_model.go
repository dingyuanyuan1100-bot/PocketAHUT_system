package user

import "gorm.io/gorm"

type User struct {
	ID          int            `json:"id" gorm:"primarykey"`
	StudentID   *string        `json:"student_id" gorm:"column:student_id"`
	Username    string         `json:"username" gorm:"unique;not null" validate:"max=20"`
	Password    *string        `json:"password" gorm:"column:password"`
	WeChatID    *string        `json:"wechat_id" gorm:"column:wechat_id;index"`
	QQNumber    *string        `json:"qq_number" gorm:"column:qq_number"`
	Email       *string        `json:"email" gorm:"column:email;type:varchar(255);uniqueIndex;"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`
	CreatedAt   int64          `json:"created_at" gorm:"not null;autoCreateTime;column:created_at"`
	LastLoginAt int64          `json:"last_login_at" gorm:"not null;default:0;column:last_login_at"`
}
