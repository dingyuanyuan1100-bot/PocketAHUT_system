package mail

import (
	"context"
	"errors"
	"testing"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/go-redis/redis/v8"
	storageRedis "github.com/domye/campus/storage/redis"
	mailStorage "github.com/domye/campus/storage/redis/mail"
)

func TestGenerateNumericVerificationCode(t *testing.T) {
	code, err := generateNumericVerificationCode(0)
	if err != nil {
		t.Fatalf("generateNumericVerificationCode(0) 返回错误: %v", err)
	}
	if len(code) != 6 {
		t.Fatalf("默认长度应为 6, got %d (%q)", len(code), code)
	}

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

func newTestServiceWithRedis(t *testing.T) *Service {
	t.Helper()
	mr := miniredis.RunT(t)
	raw := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = raw.Close() })
	return &Service{cacheRepo: mailStorage.NewCacheRepo(storageRedis.NewClient(raw))}
}

func TestVerifyAndDeleteCode(t *testing.T) {
	s := newTestServiceWithRedis(t)
	ctx := context.Background()
	require := func(t *testing.T, err error, want error) {
		t.Helper()
		if !errors.Is(err, want) {
			t.Fatalf("err = %v, want %v", err, want)
		}
	}

	// 预置验证码
	s.cacheRepo.SetVerificationCode(ctx, "k", "123456", 3600)
	require(t, s.verifyAndDeleteCode(ctx, "k", "  "), ErrVerificationCodeInvalid)

	s.cacheRepo.SetVerificationCode(ctx, "k", "123456", 3600)
	require(t, s.verifyAndDeleteCode(ctx, "k", "999999"), ErrVerificationCodeInvalid)

	s.cacheRepo.SetVerificationCode(ctx, "k", "123456", 3600)
	require(t, s.verifyAndDeleteCode(ctx, "k", "123456"), nil)
	// 验证码已删除
	v, _ := s.cacheRepo.GetVerificationCode(ctx, "k")
	if v != "" {
		t.Fatalf("验证码应已删除，got %q", v)
	}

	s.cacheRepo.SetVerificationCode(ctx, "k", "123456", 3600)
	require(t, s.verifyAndDeleteCode(ctx, "k", " 123456 "), nil)
}

func TestVerifyAndDeleteCodeStoreError(t *testing.T) {
	s := newTestServiceWithRedis(t)
	// key 不存在 → IsNil(err)=true → ErrVerificationCodeExpired
	err := s.verifyAndDeleteCode(context.Background(), "k", "123456")
	if !errors.Is(err, ErrVerificationCodeExpired) {
		t.Fatalf("err = %v, want ErrVerificationCodeExpired", err)
	}
}
