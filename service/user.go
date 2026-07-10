package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/domye/campus/common"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/domye/campus/types"
	"gorm.io/gorm"
)

// Register 用户注册
func Register(ctx context.Context, req *types.RegisterRequest) (*types.UserVO, error) {
	if err := verifyEmailCode(ctx, req.Email, req.VerifyCode); err != nil {
		return nil, err
	}

	hashedPassword, err := common.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// 直接创建，利用数据库 unique 约束检测重名，避免先查后写的竞态条件
	normalizedEmail := strings.TrimSpace(req.Email)
	user := &userDB.User{
		Username: req.Username,
		Password: &hashedPassword,
		Email:    &normalizedEmail,
	}

	if err := userDB.CreateUser(ctx, user); err != nil {
		if isDuplicateKeyError(err) {
			if _, emailErr := userDB.GetUserByEmail(ctx, normalizedEmail); emailErr == nil {
				return nil, errors.New("邮箱已被注册")
			}
			return nil, errors.New("用户名已存在")
		}
		return nil, err
	}

	return toUserVO(user), nil
}

// Login 用户登录
func Login(ctx context.Context, req *types.LoginRequest) (*types.LoginResponse, error) {
	user, err := userDB.GetUserByUsername(ctx, req.Username)
	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 数据库里可能会存在为空字符串的密码，兼容一下
	if user.Password == nil || common.StringValue(user.Password) == "" {
		return nil, errors.New("不可登录空密码账号")
	}

	if !common.CheckPassword(req.Password, *user.Password) {
		return nil, errors.New("用户名或密码错误")
	}

	now := time.Now().Unix()
	if err := userDB.UpdateLastLoginTime(ctx, user.ID, now); err != nil {
		common.SysError("登录-更新用户登录时间失败: " + err.Error())
	}
	user.LastLoginAt = now

	tokenPair, err := issueAuthTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	return &types.LoginResponse{
		Token:        tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		UserInfo:     toUserVO(user),
	}, nil
}

// GetUserByID 根据 ID 获取用户
func GetUserByID(ctx context.Context, userID string) (*types.UserVO, error) {
	user, err := userDB.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return toUserVO(user), nil
}

// toUserVO 转换为视图对象
func toUserVO(user *userDB.User) *types.UserVO {
	return &types.UserVO{
		ID:          user.ID,
		Username:    user.Username,
		StudentId:   common.StringValue(user.StudentId),
		Email:       common.StringValue(user.Email),
		WeChatId:    common.StringValue(user.WeChatId),
		QQNumber:    common.StringValue(user.QQNumber),
		HasPassword: user.Password != nil,
		CreatedAt:   user.CreatedAt,
		LastLoginAt: user.LastLoginAt,
	}
}

// ListSysBinds 获取用户绑定的所有系统
func ListSysBinds(ctx context.Context, userID string) ([]userDB.SysUserVO, error) {
	sysUsers, err := extSysUserDB.ListSysUsersByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	vos := make([]userDB.SysUserVO, 0, len(sysUsers))
	for _, su := range sysUsers {
		vos = append(vos, userDB.SysUserVO{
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
func DeleteSysBind(ctx context.Context, userID string, sysCode string) error {
	return extSysUserDB.DeleteSysUser(ctx, userID, sysCode)
}

// CheckBindStatus 检查子系统绑定状态
func CheckBindStatus(ctx context.Context, userID, sysCode string) error {
	_, err := extSysUserDB.GetSysUserByUserID(ctx, userID, sysCode)
	if err != nil {
		return errors.New("未绑定")
	}
	return nil
}

// WeChatLogin 微信登录
func WeChatLogin(ctx context.Context, code string) (*types.WeChatLoginResponse, error) {
	session, err := common.GetWeChatOpenID(code)
	if err != nil {
		return nil, fmt.Errorf("微信登录失败: %w", err)
	}

	if session.OpenID == "" {
		return nil, errors.New("获取 openid 失败")
	}

	user, err := userDB.GetUserByWeChatID(ctx, session.OpenID)
	isNew := false

	if err != nil {
		isNew = true

		// 使用 SHA256 哈希的前 12 位作为用户名后缀
		// 哈希分布均匀，碰撞概率远低于直接截取 OpenID 前 8 位
		hash := fmt.Sprintf("%x", sha256.Sum256([]byte(session.OpenID)))[:12]
		baseUsername := "wx_" + hash
		username := baseUsername

		for retry := range 4 {
			user = &userDB.User{
				Username: username,
				WeChatId: &session.OpenID,
				Password: nil,
			}
			// 这里应该创建一个新错误，按照go的习惯用err就会被外层覆盖了
			createErr := userDB.CreateUser(ctx, user)
			if createErr == nil {
				break
			}
			if !isDuplicateKeyError(createErr) || retry == 3 {
				return nil, fmt.Errorf("创建用户失败: %w", createErr)
			}
			username = baseUsername + "_" + common.GetRandomString(4)
		}
	}

	now := time.Now().Unix()
	if err := userDB.UpdateLastLoginTime(ctx, user.ID, now); err != nil {
		common.SysError("微信登录-更新用户登录时间失败: " + err.Error())
	}
	user.LastLoginAt = now

	tokenPair, err := issueAuthTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	return &types.WeChatLoginResponse{
		Token:        tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		UserInfo:     toUserVO(user),
		IsNew:        isNew,
	}, nil
}

// BindWeChat 绑定微信账号（已有用户绑定微信）
func BindWeChat(ctx context.Context, userID string, code string) error {
	session, err := common.GetWeChatOpenID(code)
	if err != nil {
		return fmt.Errorf("获取微信信息失败: %w", err)
	}

	uid, err := strconv.Atoi(userID)
	if err != nil {
		return fmt.Errorf("用户ID无效: %w", err)
	}
	return userDB.UpdateUserWeChatID(ctx, uid, &session.OpenID)
}

// UpdateProfile 更新用户资料（QQ号、用户名）
func UpdateProfile(ctx context.Context, userID string, req *types.UpdateProfileRequest) (*types.UserVO, error) {
	uid, err := strconv.Atoi(userID)
	if err != nil {
		return nil, errors.New("用户ID无效")
	}

	qqNumber := common.StringPtr(req.QQNumber)
	if err := userDB.UpdateUserQQNumber(ctx, uid, qqNumber); err != nil {
		return nil, fmt.Errorf("更新QQ号失败: %w", err)
	}

	userName := strings.TrimSpace(req.Username)
	if userName != "" {
		if err := userDB.UpdateUserUsername(ctx, uid, userName); err != nil {
			if isDuplicateKeyError(err) {
				return nil, errors.New("用户名已存在")
			}
			return nil, fmt.Errorf("更新用户名失败: %w", err)
		}
	}

	user, err := userDB.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return toUserVO(user), nil
}

// ChangePassword 修改密码（微信用户首次设置密码无需旧密码）
func ChangePassword(ctx context.Context, userID string, req *types.ChangePasswordRequest) error {
	uid, err := strconv.Atoi(userID)
	if err != nil {
		return errors.New("用户ID无效")
	}

	user, err := userDB.GetUserByID(ctx, userID)
	if err != nil {
		return errors.New("用户不存在")
	}

	if user.Password != nil {
		if req.OldPassword == "" {
			return errors.New("请输入旧密码")
		}
		if !common.CheckPassword(req.OldPassword, *user.Password) {
			return errors.New("旧密码错误")
		}
	}

	hashedPassword, err := common.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	if err := userDB.UpdateUserPassword(ctx, uid, hashedPassword); err != nil {
		return fmt.Errorf("更新密码失败: %w", err)
	}

	revokeUserSessionsAfterPasswordChange(ctx, uid)
	return nil
}

// ForgotPasswordReset 忘记密码重置：验证邮箱验证码后重置密码
func ForgotPasswordReset(ctx context.Context, email, code, newPassword string) error {
	if err := verifyEmailCode(ctx, email, code); err != nil {
		return err
	}

	user, err := userDB.GetUserByEmail(ctx, email)
	if err != nil {
		return errors.New("该邮箱未注册")
	}

	hashedPassword, err := common.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	if err := userDB.UpdateUserPassword(ctx, user.ID, hashedPassword); err != nil {
		return fmt.Errorf("重置密码失败: %w", err)
	}

	revokeUserSessionsAfterPasswordChange(ctx, user.ID)
	return nil
}

// BindEmail 绑定邮箱：验证验证码后更新用户邮箱
func BindEmail(ctx context.Context, userID string, email, code string) error {
	if err := verifyEmailCode(ctx, email, code); err != nil {
		return err
	}

	uid, err := strconv.Atoi(userID)
	if err != nil {
		return errors.New("用户ID无效")
	}

	normalizedEmail := strings.TrimSpace(email)
	if err := userDB.UpdateUserEmail(ctx, uid, &normalizedEmail); err != nil {
		if isDuplicateKeyError(err) {
			return errors.New("该邮箱已被其他账号绑定")
		}
		return fmt.Errorf("绑定邮箱失败: %w", err)
	}

	return nil
}

// isDuplicateKeyError 判断是否为数据库唯一键冲突错误
func isDuplicateKeyError(err error) bool {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate") ||
		strings.Contains(msg, "1062") ||
		strings.Contains(msg, "unique constraint")
}
