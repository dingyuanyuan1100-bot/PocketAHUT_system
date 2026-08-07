package ext_sys_user

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ExtUserRepo struct {
	db *gorm.DB
}

func NewExtUserRepo(db *gorm.DB) *ExtUserRepo {
	return &ExtUserRepo{db: db}
}

// GetSysUserByUserID 根据用户ID和系统代码获取系统用户
func (r ExtUserRepo) GetSysUserByUserID(ctx context.Context, userID, sysCode string) (*SysUser, error) {
	var sysUser SysUser
	err := r.db.WithContext(ctx).Where("user_id = ? AND sys_code = ?", userID, sysCode).First(&sysUser).Error
	if err != nil {
		return nil, err
	}
	return &sysUser, nil
}

// DeleteSysUser 删除系统用户绑定
func (r ExtUserRepo) DeleteSysUser(ctx context.Context, userID, sysCode string) error {
	return r.db.WithContext(ctx).Where("user_id = ? AND sys_code = ?", userID, sysCode).Delete(&SysUser{}).Error
}

// ListSysUsersByUserID 获取用户绑定的所有系统
func (r ExtUserRepo) ListSysUsersByUserID(ctx context.Context, userID string) ([]SysUser, error) {
	var sysUsers []SysUser
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&sysUsers).Error
	if err != nil {
		return nil, err
	}
	return sysUsers, nil
}

// UpsertSysUser 创建或更新子系统绑定。
// 支持并发调用：唯一键冲突由 PostgreSQL 原子处理。
func (r ExtUserRepo) UpsertSysUser(ctx context.Context, userID, sysCode, username, password string) error {
	return buildSysUserUpsert(r.db.WithContext(ctx), SysUser{
		UserID:   userID,
		SysCode:  sysCode,
		Username: username,
		Password: password,
	}).Error
}

// buildSysUserUpsert 使用独立 GORM 语句构造器，支持并发调用。
func buildSysUserUpsert(db *gorm.DB, sysUser SysUser) *gorm.DB {
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "sys_code"}},
		DoUpdates: clause.AssignmentColumns([]string{"username", "password"}),
	}).Create(&sysUser)
}

// GetSysUserByUsername 根据用户名和系统代码获取系统用户
func (r ExtUserRepo) GetSysUserByUsername(ctx context.Context, username, sysCode string) (*SysUser, error) {
	var sysUser SysUser
	err := r.db.WithContext(ctx).Where("username = ? AND sys_code = ?", username, sysCode).First(&sysUser).Error
	if err != nil {
		return nil, err
	}
	return &sysUser, nil
}

// UpdateVpnEnabled 更新指定系统绑定的 VPN 开关
func (r ExtUserRepo) UpdateVpnEnabled(ctx context.Context, userID, sysCode string, enabled *bool) error {
	return r.db.WithContext(ctx).Model(&SysUser{}).
		Where("user_id = ? AND sys_code = ?", userID, sysCode).
		Update("vpn_enabled", enabled).Error
}
