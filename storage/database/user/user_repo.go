package user

import (
	"context"

	"gorm.io/gorm"
)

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

// firstRecord 查询单个记录，封装 First + 错误处理样板。
func firstRecord[T any](db *gorm.DB) (*T, error) {
	var record T
	if err := db.First(&record).Error; err != nil {
		return nil, err
	}
	return &record, nil
}

// GetUserByUsername 根据用户名查询用户
func (r UserRepo) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	return firstRecord[User](r.db.WithContext(ctx).Where("username = ?", username))
}

func (r UserRepo) GetUserByID(ctx context.Context, id string) (*User, error) {
	return firstRecord[User](r.db.WithContext(ctx).Where("id = ?", id))
}

// GetUsersByIDs 批量查询用户，返回 map[int]*User
func (r UserRepo) GetUsersByIDs(ctx context.Context, ids []int) (map[int]*User, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	var users []User
	if err := buildUsersByIDsQuery(r.db.WithContext(ctx), ids).Find(&users).Error; err != nil {
		return nil, err
	}

	userMap := make(map[int]*User, len(users))
	for i := range users {
		userMap[users[i].ID] = &users[i]
	}

	return userMap, nil
}

func buildUsersByIDsQuery(db *gorm.DB, ids []int) *gorm.DB {
	var users User
	return db.Model(&users).
		Select([]string{"id", "username"}).
		Where("id IN ?", ids)
}

// GetUserByEmail 根据电子邮箱查询用户
func (r UserRepo) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	return firstRecord[User](r.db.WithContext(ctx).Where("email = ?", email))
}

// GetUserByWeChatID 根据微信 openid 查询用户
func (r UserRepo) GetUserByWeChatID(ctx context.Context, wechatID string) (*User, error) {
	return firstRecord[User](r.db.WithContext(ctx).Where("wechat_id = ?", wechatID))
}

// UpdateLastLoginTime 更新最后登录时间
func (r UserRepo) UpdateLastLoginTime(ctx context.Context, userID int, lastLoginAt int64) error {
	return r.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("last_login_at", lastLoginAt).Error
}

// UpdateUserWeChatID 更新用户的微信 openid
func (r UserRepo) UpdateUserWeChatID(ctx context.Context, userID int, wechatID *string) error {
	return r.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("wechat_id", wechatID).Error
}

// UpdateUserProfile 批量更新用户资料字段（仅包含需要变更的列）。
// 调用方负责校验字段合法性；username 冲突由唯一索引返回 duplicate key 错误。
func (r UserRepo) UpdateUserProfile(ctx context.Context, userID int, updates map[string]any) error {
	if len(updates) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Updates(updates).Error
}

// UpdateUserPassword 更新用户密码。
// 零行更新不代表成功：目标用户可能已在调用方确认身份后被删除或软删除。
func (r UserRepo) UpdateUserPassword(ctx context.Context, userID int, hashedPassword string) error {
	result := r.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("password", hashedPassword)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// UpdateUserEmail 更新用户邮箱
func (r UserRepo) UpdateUserEmail(ctx context.Context, userID int, email *string) error {
	return r.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("email", email).Error
}
