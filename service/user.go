package service

import (
	"errors"
	"strconv"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/dao"
	"github.com/domye/campus/model"
)

// Register 用户注册
func Register(req *model.RegisterRequest) (*model.UserVO, error) {
	// 检查用户名是否已存在
	exists, err := dao.UserExists(req.Username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("用户名已存在")
	}

	// 加密密码
	hashedPassword, err := common.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// 创建用户
	user := &model.User{
		Username: req.Username,
		Password: hashedPassword,
	}

	if err := dao.CreateUser(user); err != nil {
		return nil, err
	}

	return toUserVO(user), nil
}

// Login 用户登录
func Login(req *model.LoginRequest) (*model.LoginResponse, error) {
	// 查询用户
	user, err := dao.GetUserByUsername(req.Username)
	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 验证密码
	if !common.CheckPassword(req.Password, user.Password) {
		return nil, errors.New("用户名或密码错误")
	}

	// 更新最后登录时间
	now := time.Now().Unix()
	_ = dao.UpdateLastLoginTime(user.ID, now)
	user.LastLoginAt = now

	// 生成 token
	token, err := common.GenerateToken(strconv.Itoa(user.ID), user.Username)
	if err != nil {
		return nil, err
	}

	return &model.LoginResponse{
		Token:    token,
		UserInfo: toUserVO(user),
	}, nil
}

// GetUserByID 根据 ID 获取用户
func GetUserByID(userID string) (*model.UserVO, error) {
	user, err := dao.GetUserByID(userID)
	if err != nil {
		return nil, err
	}
	return toUserVO(user), nil
}

// toUserVO 转换为视图对象
func toUserVO(user *model.User) *model.UserVO {
	return &model.UserVO{
		ID:          user.ID,
		Username:    user.Username,
		StudentId:   user.StudentId,
		WeChatId:    user.WeChatId,
		CreatedAt:   user.CreatedAt,
		LastLoginAt: user.LastLoginAt,
	}
}

// ListSysBinds 获取用户绑定的所有系统
func ListSysBinds(userID string) ([]model.SysUserVO, error) {
	sysUsers, err := dao.ListSysUsersByUserID(userID)
	if err != nil {
		return nil, err
	}
	vos := make([]model.SysUserVO, 0, len(sysUsers))
	for _, su := range sysUsers {
		vos = append(vos, model.SysUserVO{
			UserID:      su.UserID,
			SysCode:     su.SysCode,
			Username:    su.Username,
			CreatedAt:   su.CreatedAt,
			LastLoginAt: su.LastLoginAt,
		})
	}
	return vos, nil
}

// DeleteDormBind 删除晚寝系统绑定
func DeleteSysBind(userID string, sysCode string) error {
	return dao.DeleteSysUser(userID, sysCode)
}

func CheckBindStatus(userID, sysCode string) error {
	_, err := dao.GetSysUserByUserID(userID, sysCode)
	if err != nil {
		return errors.New("未绑定")
	}
	return nil
}
