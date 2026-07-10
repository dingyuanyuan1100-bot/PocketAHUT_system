package service

import (
	"errors"
	"testing"

	userDB "github.com/domye/campus/storage/database/user"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestIsDuplicateKeyError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "gorm duplicated key", err: gorm.ErrDuplicatedKey, want: true},
		{name: "postgres duplicate text", err: errors.New("duplicate key value violates unique constraint"), want: true},
		{name: "mysql 1062", err: errors.New("Error 1062: Duplicate entry"), want: true},
		{name: "unique constraint", err: errors.New("UNIQUE CONSTRAINT failed: users.username"), want: true},
		{name: "non duplicate", err: errors.New("record not found"), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, isDuplicateKeyError(tt.err))
		})
	}
}

func TestToUserVOMapsPointerFieldsAndPasswordPresence(t *testing.T) {
	password := "hashed-password"
	studentID := "20260001"
	email := "tester@example.com"
	wechatID := "wx-openid"
	qqNumber := "123456"

	vo := toUserVO(&userDB.User{
		ID:          42,
		Username:    "tester",
		StudentId:   &studentID,
		Password:    &password,
		Email:       &email,
		WeChatId:    &wechatID,
		QQNumber:    &qqNumber,
		CreatedAt:   1700000000,
		LastLoginAt: 1700000100,
	})

	require.Equal(t, 42, vo.ID)
	require.Equal(t, "tester", vo.Username)
	require.Equal(t, studentID, vo.StudentId)
	require.Equal(t, email, vo.Email)
	require.Equal(t, wechatID, vo.WeChatId)
	require.Equal(t, qqNumber, vo.QQNumber)
	require.True(t, vo.HasPassword)
	require.Equal(t, int64(1700000000), vo.CreatedAt)
	require.Equal(t, int64(1700000100), vo.LastLoginAt)
}

func TestToUserVOConvertsNilPointersToEmptyValues(t *testing.T) {
	vo := toUserVO(&userDB.User{
		ID:       7,
		Username: "wechat-user",
	})

	require.Equal(t, 7, vo.ID)
	require.Equal(t, "wechat-user", vo.Username)
	require.Equal(t, "", vo.StudentId)
	require.Equal(t, "", vo.Email)
	require.Equal(t, "", vo.WeChatId)
	require.Equal(t, "", vo.QQNumber)
	require.False(t, vo.HasPassword)
}
