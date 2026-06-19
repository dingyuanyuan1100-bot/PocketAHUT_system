package service

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/model"
	"github.com/domye/campus/types"
	"gorm.io/gorm"
)

// Register 用户注册
func Register(req *types.RegisterRequest) (*types.UserVO, error) {
	// 加密密码
	hashedPassword, err := common.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// 直接创建，利用数据库 unique 约束检测重名，避免先查后写的竞态条件
	user := &model.User{
		Username: req.Username,
		Password: hashedPassword,
	}

	if err := model.CreateUser(user); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, errors.New("用户名已存在")
		}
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
	if err := model.UpdateLastLoginTime(user.ID, now); err != nil {
		common.SysError("登录-更新用户登录时间失败: " + err.Error())
	}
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
		QQNumber:    user.QQNumber,
		HasPassword: user.Password != "",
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

// DeleteSysBind 删除子系统绑定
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

// WeChatLogin 微信登录
func WeChatLogin(code string) (*types.WeChatLoginResponse, error) {
	// 获取微信 openid
	session, err := common.GetWeChatOpenID(code)
	if err != nil {
		return nil, fmt.Errorf("微信登录失败: %v", err)
	}

	if session.OpenID == "" {
		return nil, errors.New("获取 openid 失败")
	}

	// 根据 openid 查找用户
	user, err := model.GetUserByWeChatID(session.OpenID)
	isNew := false

	if err != nil {
		// 用户不存在，创建新用户
		isNew = true
		user = &model.User{
			Username: "wx_" + session.OpenID[:8], // 生成默认用户名
			WeChatId: session.OpenID,
			Password: "", // 微信用户不需要密码
		}
		if err := model.CreateUser(user); err != nil {
			return nil, fmt.Errorf("创建用户失败: %v", err)
		}
	}

	// 更新最后登录时间
	now := time.Now().Unix()
	if err := model.UpdateLastLoginTime(user.ID, now); err != nil {
		common.SysError("微信登录-更新用户登录时间失败: " + err.Error())
	}
	user.LastLoginAt = now

	// 生成 token
	token, err := common.GenerateToken(strconv.Itoa(user.ID), user.Username)
	if err != nil {
		return nil, err
	}

	return &types.WeChatLoginResponse{
		Token:    token,
		UserInfo: toUserVO(user),
		IsNew:    isNew,
	}, nil
}

// BindWeChat 绑定微信账号（已有用户绑定微信）
func BindWeChat(userID string, code string) error {
	// 获取微信 openid
	session, err := common.GetWeChatOpenID(code)
	if err != nil {
		return fmt.Errorf("获取微信信息失败: %v", err)
	}

	// 更新用户的微信 openid
	uid, err := strconv.Atoi(userID)
	if err != nil {
		return fmt.Errorf("用户ID无效: %w", err)
	}
	return model.UpdateUserWeChatID(uid, session.OpenID)
}

// UpdateProfile 更新用户资料（QQ号、用户名）
func UpdateProfile(userID string, req *types.UpdateProfileRequest) (*types.UserVO, error) {
	uid, err := strconv.Atoi(userID)
	if err != nil {
		return nil, errors.New("用户ID无效")
	}

	if req.QQNumber != "" {
		if err := model.UpdateUserQQNumber(uid, req.QQNumber); err != nil {
			return nil, fmt.Errorf("更新失败: %v", err)
		}
	}

	if req.Username != "" {
		if err := model.UpdateUserUsername(uid, req.Username); err != nil {
			if isDuplicateKeyError(err) {
				return nil, errors.New("用户名已存在")
			}
			return nil, fmt.Errorf("更新失败: %v", err)
		}
	}

	user, err := model.GetUserByID(userID)
	if err != nil {
		return nil, err
	}
	return toUserVO(user), nil
}

// ChangePassword 修改密码（微信用户首次设置密码无需旧密码）
func ChangePassword(userID string, req *types.ChangePasswordRequest) error {
	uid, err := strconv.Atoi(userID)
	if err != nil {
		return errors.New("用户ID无效")
	}

	user, err := model.GetUserByID(userID)
	if err != nil {
		return errors.New("用户不存在")
	}

	// 如果用户已有密码，需验证旧密码
	if user.Password != "" {
		if req.OldPassword == "" {
			return errors.New("请输入旧密码")
		}
		if !common.CheckPassword(req.OldPassword, user.Password) {
			return errors.New("旧密码错误")
		}
	}

	// 加密新密码
	hashedPassword, err := common.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("密码加密失败: %v", err)
	}

	if err := model.UpdateUserPassword(uid, hashedPassword); err != nil {
		return fmt.Errorf("更新密码失败: %v", err)
	}

	return nil
}

// isDuplicateKeyError 判断是否为数据库唯一键冲突错误
func isDuplicateKeyError(err error) bool {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	// MySQL Error 1062 / SQLite 等原始错误消息兜底
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate") ||
		strings.Contains(msg, "1062") ||
		strings.Contains(msg, "unique constraint")
}
