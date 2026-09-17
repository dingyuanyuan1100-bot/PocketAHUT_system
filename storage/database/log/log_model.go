// Package log 定义登录/操作日志的持久化模型。
// 登录类型枚举的唯一数据源在 internal/shared/oplog（Recorder），此处不重复定义，
// 避免与 oplog.LoginType 数值漂移（曾出现 type=8 同时表示邮箱登录与学习通登录）。
package log

import (
	"time"

	"github.com/domye/campus/internal/shared/oplog"
)

type LoginLog struct {
	ID         int64           `gorm:"primaryKey;autoIncrement"`
	UserID     string          `gorm:"index:idx_login_user;size:32;not null"`
	Username   string          `gorm:"size:64;not null"`
	IP         string          `gorm:"size:45;not null"`
	UserAgent  string          `gorm:"size:512;not null;default:''"`
	Type       oplog.LoginType `gorm:"index;not null;default:0"` // 登录类型
	Success    int             `gorm:"index;not null"`           // 1-成功 0-失败（不用 default）
	FailReason *string         `gorm:"size:128"`
	CreatedAt  time.Time       `gorm:"index:idx_login_created;not null;autoCreateTime"`
}

// ---------- 操作日志（统一记录关键操作，含成功/失败和请求内容） ----------

type OperationLog struct {
	ID           int64     `gorm:"primaryKey;autoIncrement"`
	UserID       string    `gorm:"index:idx_op_user;size:32;not null"`
	Username     string    `gorm:"size:64;not null;default:''"`
	IP           string    `gorm:"size:45;not null"`
	Type         int       `gorm:"index;not null;default:0"` // 所属子系统
	Action       string    `gorm:"size:64;index;not null"`   // 操作标识
	Detail       string    `gorm:"type:text;not null"`       // 请求内容 / 操作详情 JSON
	Success      int       `gorm:"index;not null"`           // 1-成功 0-失败
	ErrorMessage *string   `gorm:"size:512"`                 // 错误信息（失败时记录）
	Duration     int64     `gorm:"not null;default:0"`       // 耗时（毫秒）
	CreatedAt    time.Time `gorm:"index:idx_op_created;not null;autoCreateTime"`
}
