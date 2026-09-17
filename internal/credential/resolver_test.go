package credential_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/domye/campus/internal/credential"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
)

// mockRepo 测试用 mock
type mockRepo struct {
	byUserID *extSysUserDB.SysUser
	byUser   *extSysUserDB.SysUser
	err      error
	// queries 统计按 userID 的绑定查询次数，用于验证「已持有绑定行则不重复查库」。
	queries atomic.Int64
}

func (m *mockRepo) GetSysUserByUserID(_ context.Context, _, _ string) (*extSysUserDB.SysUser, error) {
	m.queries.Add(1)
	return m.byUserID, m.err
}
func (m *mockRepo) GetSysUserByUsername(_ context.Context, _, _ string) (*extSysUserDB.SysUser, error) {
	return m.byUser, m.err
}
func (m *mockRepo) DeleteSysUser(_ context.Context, _, _ string) error { return nil }
func (m *mockRepo) ListSysUsersByUserID(_ context.Context, _ string) ([]extSysUserDB.SysUser, error) {
	return nil, nil
}
func (m *mockRepo) UpsertSysUser(_ context.Context, _, _, _, _ string) error { return nil }
func (m *mockRepo) GetSysUserByUsernameCtx(_ context.Context, _, _ string) (*extSysUserDB.SysUser, error) {
	return m.byUser, m.err
}
func (m *mockRepo) UpdateVpnEnabled(_ context.Context, _, _ string, _ *bool) error { return nil }

func TestResolver_ResolveByUserID_Success(t *testing.T) {
	enc, err := credential.EncryptSysPassword("secret")
	if err != nil {
		t.Fatal(err)
	}
	repo := &mockRepo{byUserID: &extSysUserDB.SysUser{Username: "user1", Password: enc}}
	resolver := credential.NewResolver(repo)

	account, password, err := resolver.ResolveByUserID(context.Background(), "uid", "sys", "未绑定")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if account != "user1" || password != "secret" {
		t.Fatalf("got (%q, %q), want (\"user1\", \"secret\")", account, password)
	}
}

func TestResolver_ResolveByUserID_NotFound(t *testing.T) {
	repo := &mockRepo{err: errors.New("record not found")}
	resolver := credential.NewResolver(repo)

	_, _, err := resolver.ResolveByUserID(context.Background(), "uid", "sys", "未绑定")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestResolver_ResolveByUsername_Success(t *testing.T) {
	enc, err := credential.EncryptSysPassword("pass123")
	if err != nil {
		t.Fatal(err)
	}
	repo := &mockRepo{byUser: &extSysUserDB.SysUser{Username: "student01", Password: enc}}
	resolver := credential.NewResolver(repo)

	account, password, err := resolver.ResolveByUsername(context.Background(), "student01", "sys", "未绑定")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if account != "student01" || password != "pass123" {
		t.Fatalf("got (%q, %q), want (\"student01\", \"pass123\")", account, password)
	}
}
