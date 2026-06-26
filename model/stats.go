package model

import "time"

// ---------- 登录日志 ----------

// LoginTypeSub 子系统登录类型（用于 Type 字段）
const (
	LoginTypePassword  = 1 // 密码登录
	LoginTypeWeChat    = 2 // 微信登录
	LoginTypeRegister  = 3 // 注册
	LoginTypeVpnCas    = 4 // VPN 网关登录
	LoginTypeJwxt      = 5 // 教务系统登录
	LoginTypeDorm      = 6 // 晚寝系统登录
	LoginTypeElectricity = 7 // 电费系统登录
)

type LoginLog struct {
	ID         int64     `gorm:"primaryKey;autoIncrement"`
	UserID     string    `gorm:"index:idx_login_user;size:32;not null"`
	Username   string    `gorm:"size:64;not null"`
	IP         string    `gorm:"size:45;not null"`
	UserAgent  string    `gorm:"size:512;not null;default:''"`
	Type       int       `gorm:"index;not null;default:0"`       // 登录类型
	Success    int       `gorm:"index;not null"`                 // 1-成功 0-失败（不用 default）
	FailReason *string   `gorm:"size:128"`
	CreatedAt  time.Time `gorm:"index:idx_login_created;not null;autoCreateTime"`
}

// ---------- 操作日志（统一记录关键操作，含成功/失败和请求内容） ----------

type OperationLog struct {
	ID           int64     `gorm:"primaryKey;autoIncrement"`
	UserID       string    `gorm:"index:idx_op_user;size:32;not null"`
	Username     string    `gorm:"size:64;not null;default:''"`
	IP           string    `gorm:"size:45;not null"`
	Type         int       `gorm:"index;not null;default:0"`       // 所属子系统
	Action       string    `gorm:"size:64;index;not null"`         // 操作标识
	Detail       string    `gorm:"type:text;not null"`             // 请求内容 / 操作详情 JSON
	Success      int       `gorm:"index;not null"`                 // 1-成功 0-失败
	ErrorMessage *string   `gorm:"size:512"`                       // 错误信息（失败时记录）
	Duration     int64     `gorm:"not null;default:0"`             // 耗时（毫秒）
	CreatedAt    time.Time `gorm:"index:idx_op_created;not null;autoCreateTime"`
}

// ---------- CRUD ----------

func CreateLoginLog(log *LoginLog) error {
	return db.Create(log).Error
}

func BatchCreateLoginLogs(logs []LoginLog) error {
	if len(logs) == 0 {
		return nil
	}
	return db.CreateInBatches(logs, 500).Error
}

func CreateOperationLog(log *OperationLog) error {
	return db.Create(log).Error
}

func BatchCreateOperationLogs(logs []OperationLog) error {
	if len(logs) == 0 {
		return nil
	}
	return db.CreateInBatches(logs, 500).Error
}
