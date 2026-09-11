package session

import (
	"context"
	"errors"
	"testing"
	"time"
)

// fakeRetrier 记录 ensure/attempt 调用轨迹的替身。
type fakeRetrier struct {
	ensureForce   []bool   // ensure 被调用的 force 序列
	attempted     int      // attempt 调用次数
	attemptBodies [][]byte // 每次 attempt 返回的 body
	attemptStatus []int    // 每次 attempt 返回的状态码
	expired       func([]byte) bool
	ensureErr     error
	attemptErr    error
}

func (f *fakeRetrier) ensure(ctx context.Context, force bool) (string, error) {
	f.ensureForce = append(f.ensureForce, force)
	return "c", f.ensureErr
}

func (f *fakeRetrier) attempt(ctx context.Context, c string) (SessionResult, error) {
	if f.attemptErr != nil {
		return SessionResult{}, f.attemptErr
	}
	i := f.attempted
	f.attempted++
	return SessionResult{Body: f.attemptBodies[i], StatusCode: f.attemptStatus[i]}, nil
}

func newFake(bodies [][]byte, status []int, expiredFn func([]byte) bool) *fakeRetrier {
	return &fakeRetrier{attemptBodies: bodies, attemptStatus: status, expired: expiredFn}
}

func (f *fakeRetrier) isExpired(r SessionResult) bool { return f.expired(r.Body) }

func TestRetryWithSession_FirstAttemptSucceeds(t *testing.T) {
	f := newFake([][]byte{[]byte("ok")}, []int{200}, func(b []byte) bool { return false })
	policy := SessionRetryPolicy{MaxAttempts: 3, Backoff: 0}

	got, err := RetryWithSession(context.Background(), policy, f.ensure, f.attempt, f.isExpired, errors.New("exhausted"))
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if string(got.Body) != "ok" {
		t.Fatalf("body = %q, want ok", got.Body)
	}
	if f.attempted != 1 {
		t.Fatalf("attempts = %d, want 1", f.attempted)
	}
	if len(f.ensureForce) != 1 || f.ensureForce[0] {
		t.Fatalf("ensure force sequence = %v, want [false]", f.ensureForce)
	}
}

func TestRetryWithSession_ExpiredOnceThenSucceeds(t *testing.T) {
	f := newFake([][]byte{[]byte("expired"), []byte("ok")}, []int{401, 200},
		func(b []byte) bool { return string(b) == "expired" })
	policy := SessionRetryPolicy{MaxAttempts: 3, Backoff: 0}

	got, err := RetryWithSession(context.Background(), policy, f.ensure, f.attempt, f.isExpired, errors.New("exhausted"))
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if string(got.Body) != "ok" {
		t.Fatalf("body = %q, want ok", got.Body)
	}
	if f.attempted != 2 {
		t.Fatalf("attempts = %d, want 2", f.attempted)
	}
	// 首次不强制，过期重试强制重登
	want := []bool{false, true}
	if len(f.ensureForce) != 2 || f.ensureForce[0] != want[0] || f.ensureForce[1] != want[1] {
		t.Fatalf("ensure force sequence = %v, want [false true]", f.ensureForce)
	}
}

func TestRetryWithSession_Exhausted(t *testing.T) {
	f := newFake([][]byte{[]byte("expired"), []byte("expired")}, []int{401, 401},
		func(b []byte) bool { return true })
	policy := SessionRetryPolicy{MaxAttempts: 2, Backoff: 0}

	_, err := RetryWithSession(context.Background(), policy, f.ensure, f.attempt, f.isExpired, errors.New("exhausted"))
	if err == nil || err.Error() != "exhausted" {
		t.Fatalf("err = %v, want exhausted", err)
	}
	if f.attempted != 2 {
		t.Fatalf("attempts = %d, want 2", f.attempted)
	}
}

func TestRetryWithSession_EnsureErrorPropagates(t *testing.T) {
	f := newFake([][]byte{[]byte("x")}, []int{200}, func(b []byte) bool { return false })
	f.ensureErr = errors.New("ensure boom")
	policy := SessionRetryPolicy{MaxAttempts: 2, Backoff: 0}

	_, err := RetryWithSession(context.Background(), policy, f.ensure, f.attempt, f.isExpired, errors.New("exhausted"))
	if err == nil || err.Error() != "ensure boom" {
		t.Fatalf("err = %v, want ensure boom", err)
	}
}

func TestRetryWithSession_AttemptErrorPropagates(t *testing.T) {
	f := newFake([][]byte{[]byte("x")}, []int{200}, func(b []byte) bool { return false })
	f.attemptErr = errors.New("attempt boom")
	policy := SessionRetryPolicy{MaxAttempts: 2, Backoff: 0}

	_, err := RetryWithSession(context.Background(), policy, f.ensure, f.attempt, f.isExpired, errors.New("exhausted"))
	if err == nil || err.Error() != "attempt boom" {
		t.Fatalf("err = %v, want attempt boom", err)
	}
}

func TestBackoffDelay(t *testing.T) {
	base := 200 * time.Millisecond
	cases := []struct {
		attempt int
		want    time.Duration
	}{
		{1, base},
		{2, 2 * base},
		{3, 4 * base},
		{4, 8 * base},
	}
	for _, c := range cases {
		if got := BackoffDelay(c.attempt, base); got != c.want {
			t.Fatalf("BackoffDelay(%d) = %v, want %v", c.attempt, got, c.want)
		}
	}
}
