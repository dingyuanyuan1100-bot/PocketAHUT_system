package user

import (
	"context"

	"gorm.io/gorm"
)

// DefaultUserRepo 包级默认仓库（供 mail service 等非 DI 场景使用）
var DefaultUserRepo UserRepo

func SetDB(db *gorm.DB) {
	DefaultUserRepo = NewUserRepo(db)
}

type UserRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) UserRepo {
	return UserRepo{db}
}

// CreateUser 创建用户

func (r UserRepo) CreateUser(ctx context.Context, user *User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// GetUserByUsername 根据用户名查询用户
func (r UserRepo) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	var user User
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByID 根据 ID 查询用户（包级函数，供 mail service 等兼容）
func GetUserByID(ctx context.Context, id string) (*User, error) {
	return DefaultUserRepo.GetUserByID(ctx, id)
}

func (r UserRepo) GetUserByID(ctx context.Context, id string) (*User, error) {
	var user User
	err := r.db.WithContext(ctx).First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUsersByIDs 批量查询用户，返回 map[int]*User
func (r UserRepo) GetUsersByIDs(ctx context.Context, ids []int) (map[int]*User, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	var users []User
	if err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&users).Error; err != nil {
		return nil, err
	}

	userMap := make(map[int]*User, len(users))
	for i := range users {
		userMap[users[i].ID] = &users[i]
	}

	return userMap, nil
}

// GetUserByEmail 根据电子邮箱查询用户
func (r UserRepo) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByWeChatID 根据微信 openid 查询用户
func (r UserRepo) GetUserByWeChatID(ctx context.Context, wechatID string) (*User, error) {
	var user User
	err := r.db.WithContext(ctx).Where("wechat_id = ?", wechatID).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateLastLoginTime 更新最后登录时间
func (r UserRepo) UpdateLastLoginTime(ctx context.Context, userID int, lastLoginAt int64) error {
	return r.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("last_login_at", lastLoginAt).Error
}

// UpdateUserWeChatID 更新用户的微信 openid
func (r UserRepo) UpdateUserWeChatID(ctx context.Context, userID int, wechatID *string) error {
	return r.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("wechat_id", wechatID).Error
}

// UpdateUserQQNumber 更新用户的 QQ 号
func (r UserRepo) UpdateUserQQNumber(ctx context.Context, userID int, qqNumber *string) error {
	return r.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("qq_number", qqNumber).Error
}

// UpdateUserUsername 更新用户用户名
func (r UserRepo) UpdateUserUsername(ctx context.Context, userID int, username string) error {
	return r.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("username", username).Error
}

// UpdateUserPassword 更新用户密码
func (r UserRepo) UpdateUserPassword(ctx context.Context, userID int, hashedPassword string) error {
	return r.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("password", hashedPassword).Error
}

// UpdateUserEmail 更新用户邮箱
func (r UserRepo) UpdateUserEmail(ctx context.Context, userID int, email *string) error {
	return r.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("email", email).Error
}
