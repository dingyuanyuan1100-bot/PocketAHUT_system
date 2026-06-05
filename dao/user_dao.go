package dao

import (
	"github.com/domye/campus/model"
	"gorm.io/gorm"
)

// CreateUser 创建用户
func CreateUser(user *model.User) error {
	return model.DB.Create(user).Error
}

// GetUserByUsername 根据用户名查询用户
func GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	err := model.DB.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByID 根据 ID 查询用户
func GetUserByID(id int) (*model.User, error) {
	var user model.User
	err := model.DB.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser 更新用户信息
func UpdateUser(user *model.User) error {
	return model.DB.Save(user).Error
}

// UpdateLastLoginTime 更新最后登录时间
func UpdateLastLoginTime(userID int, lastLoginAt int64) error {
	return model.DB.Model(&model.User{}).Where("id = ?", userID).Update("last_login_at", lastLoginAt).Error
}

// DeleteUser 软删除用户
func DeleteUser(id int) error {
	return model.DB.Delete(&model.User{}, id).Error
}

// UserExists 检查用户名是否存在
func UserExists(username string) (bool, error) {
	var count int64
	err := model.DB.Model(&model.User{}).Where("username = ?", username).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetSysUserByUserID 根据用户ID和系统代码获取系统用户
func GetSysUserByUserID(userID int, sysCode string) (*model.SysUser, error) {
	var sysUser model.SysUser
	err := model.DB.Where("user_id = ? AND sys_code = ?", userID, sysCode).First(&sysUser).Error
	if err != nil {
		return nil, err
	}
	return &sysUser, nil
}

// CreateSysUser 创建系统用户绑定
func CreateSysUser(sysUser *model.SysUser) error {
	return model.DB.Create(sysUser).Error
}

// DeleteSysUser 删除系统用户绑定
func DeleteSysUser(userID int, sysCode string) error {
	return model.DB.Where("user_id = ? AND sys_code = ?", userID, sysCode).Delete(&model.SysUser{}).Error
}

// ListSysUsersByUserID 获取用户绑定的所有系统
func ListSysUsersByUserID(userID int) ([]model.SysUser, error) {
	var sysUsers []model.SysUser
	err := model.DB.Where("user_id = ?", userID).Find(&sysUsers).Error
	if err != nil {
		return nil, err
	}
	return sysUsers, nil
}

// UpdateSysUser 更新系统用户绑定
func UpdateSysUser(sysUser *model.SysUser) error {
	return model.DB.Save(sysUser).Error
}

// GetUserByWeChatId 根据 WeChatId 查询用户
func GetUserByWeChatId(wechatId string) (*model.User, error) {
	var user model.User
	err := model.DB.Where("wechat_id = ?", wechatId).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}
