package mail

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestGenerateNumericVerificationCode(t *testing.T) {
	// 默认长度
	code, err := generateNumericVerificationCode(0)
	if err != nil {
		t.Fatalf("generateNumericVerificationCode(0) 返回错误: %v", err)
	}
	if len(code) != 6 {
		t.Fatalf("默认长度应为 6, got %d (%q)", len(code), code)
	}

	// 指定长度 + 全数字
	code, err = generateNumericVerificationCode(8)
	if err != nil {
		t.Fatalf("generateNumericVerificationCode(8) 返回错误: %v", err)
	}
	if len(code) != 8 {
		t.Fatalf("长度应为 8, got %d (%q)", len(code), code)
	}
	for _, ch := range code {
		if ch < '0' || ch > '9' {
			t.Fatalf("验证码包含非数字字符: %q", code)
		}
	}

	// 随机性基本验证：多次生成不全相同
	seen := make(map[string]bool)
	for i := 0; i < 20; i++ {
		c, err := generateNumericVerificationCode(6)
		if err != nil {
			t.Fatalf("generateNumericVerificationCode 返回错误: %v", err)
		}
		seen[c] = true
	}
	if len(seen) < 2 {
		t.Fatalf("验证码随机性异常，20 次生成几乎相同: %v", seen)
	}
}

// stubCodeStore 内存版 VerificationCodeStore，供 verifyAndDeleteCode 定向测试。
type stubCodeStore struct {
	values  map[string]string
	deleted []string
	getErr  error
}

func (s *stubCodeStore) Set(_ context.Context, key, value string, _ time.Duration) error {
	s.values[key] = value
	return nil
}

func (s *stubCodeStore) Get(_ context.Context, key string) (string, error) {
	if s.getErr != nil {
		return "", s.getErr
	}
	return s.values[key], nil
}

func (s *stubCodeStore) Delete(_ context.Context, key string) error {
	s.deleted = append(s.deleted, key)
	return nil
}

func TestVerifyAndDeleteCode(t *testing.T) {
	store := &stubCodeStore{values: map[string]string{"k": "123456"}}
	s := &Service{codeStore: store}

	tests := []struct {
		name    string
		key     string
		code    string
		wantErr error
		wantDel bool
	}{
		{"空白验证码", "k", "  ", ErrVerificationCodeInvalid, false},
		{"验证码不匹配", "k", "999999", ErrVerificationCodeInvalid, false},
		{"验证码正确且删除", "k", "123456", nil, true},
		{"验证码正确但带空白", "k", " 123456 ", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store.deleted = nil
			store.values = map[string]string{"k": "123456"}
			err := s.verifyAndDeleteCode(context.Background(), tt.key, tt.code)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			gotDel := len(store.deleted) > 0
			if gotDel != tt.wantDel {
				t.Fatalf("deleted = %v, want %v (deleted=%v)", gotDel, tt.wantDel, store.deleted)
			}
		})
	}
}

func TestVerifyAndDeleteCodeStoreError(t *testing.T) {
	store := &stubCodeStore{values: map[string]string{}, getErr: errors.New("redis down")}
	s := &Service{codeStore: store}
	err := s.verifyAndDeleteCode(context.Background(), "k", "123456")
	if !errors.Is(err, store.getErr) {
		t.Fatalf("err = %v, want 底层存储错误", err)
	}
}
