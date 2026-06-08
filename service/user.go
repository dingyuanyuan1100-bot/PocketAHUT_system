package service

import (
	"errors"
	"github.com/domye/campus/types"
	"strconv"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/model"
)

// Register 用户注册
func Register(req *types.RegisterRequest) (*types.UserVO, error) {
	// 检查用户名是否已存在
	exists, err := model.UserExists(req.Username)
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

	if err := model.CreateUser(user); err != nil {
		return nil, err
	}

	return toUserVO(user), nil
}

// Login 用户登录
func Login(req *types.LoginRequest) (*types.LoginResponse, error) {
	// 查询用户
	user, err := model.GetUserByUsername(req.Username)
	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 验证密码
	if !common.CheckPassword(req.Password, user.Password) {
		return nil, errors.New("用户名或密码错误")
	}

	// 更新最后登录时间
	now := time.Now().Unix()
	_ = model.UpdateLastLoginTime(user.ID, now)
	user.LastLoginAt = now

	// 生成 token
	token, err := common.GenerateToken(strconv.Itoa(user.ID), user.Username)
	if err != nil {
		return nil, err
	}

	return &types.LoginResponse{
		Token:    token,
		UserInfo: toUserVO(user),
	}, nil
}

// GetUserByID 根据 ID 获取用户
func GetUserByID(userID string) (*types.UserVO, error) {
	user, err := model.GetUserByID(userID)
	if err != nil {
		return nil, err
	}
	return toUserVO(user), nil
}

// toUserVO 转换为视图对象
func toUserVO(user *model.User) *types.UserVO {
	return &types.UserVO{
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
	sysUsers, err := model.ListSysUsersByUserID(userID)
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

// DeleteDormBind 删除系统绑定
func DeleteSysBind(userID string, sysCode string) error {
	return model.DeleteSysUser(userID, sysCode)
}

func CheckBindStatus(userID, sysCode string) error {
	_, err := model.GetSysUserByUserID(userID, sysCode)
	if err != nil {
		return errors.New("未绑定")
	}
	return nil
}
