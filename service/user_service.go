package service

import (
	"errors"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/dao"
	"github.com/domye/campus/model"
)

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
	Token    string      `json:"token"`
	UserInfo *UserVO     `json:"user_info"`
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

// Register 用户注册
func Register(req *RegisterRequest) (*UserVO, error) {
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
func Login(req *LoginRequest) (*LoginResponse, error) {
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
	token, err := common.GenerateToken(user.ID, user.Username)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Token:    token,
		UserInfo: toUserVO(user),
	}, nil
}

// GetUserByID 根据 ID 获取用户
func GetUserByID(userID int) (*UserVO, error) {
	user, err := dao.GetUserByID(userID)
	if err != nil {
		return nil, err
	}
	return toUserVO(user), nil
}

// toUserVO 转换为视图对象
func toUserVO(user *model.User) *UserVO {
	return &UserVO{
		ID:          user.ID,
		Username:    user.Username,
		StudentId:   user.StudentId,
		WeChatId:    user.WeChatId,
		CreatedAt:   user.CreatedAt,
		LastLoginAt: user.LastLoginAt,
	}
}