package application

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/domye/campus/internal/shared/oplog"
	"github.com/domye/campus/pkg/dbutil"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// withWechatServer 启动返回指定 JSON body 的微信模拟 server，并在其生效期间执行 fn。
func withWechatServer(t *testing.T, body string, fn func()) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	weChatConfig = WeChatMiniConfig{AppID: "app-id", AppSecret: "app-secret"}
	withTestWechatClient(t, server.URL, fn)
}

func TestWeChatLoginExistingUser(t *testing.T) {
	withWechatServer(t, `{"openid":"open-id-1","session_key":"k","errcode":0,"errmsg":"ok"}`, func() {
		svc, recorder, userRepo, _, _, _ := newTestService(t)
		userRepo.onGetUserByWeChatID = func(ctx context.Context, wechatID string) (*userDB.User, error) {
			require.Equal(t, "open-id-1", wechatID)
			return &userDB.User{ID: 3, Username: "alice", WeChatID: strPtr("open-id-1")}, nil
		}

		resp, err := svc.WeChatLogin(context.Background(), "login-code", "1.2.3.4", "ua")
		require.NoError(t, err)
		require.False(t, resp.IsNew, "已注册用户不应标记为新用户")
		require.Equal(t, "alice", resp.UserInfo.Username)
		require.NotEmpty(t, resp.Token)

		lg := recorder.lastLogin()
		require.NotNil(t, lg)
		require.Equal(t, oplog.LoginTypeWeChat, lg.LoginType)
		require.Equal(t, 1, lg.Success)
	})
}

func TestWeChatLoginAutoRegister(t *testing.T) {
	withWechatServer(t, `{"openid":"open-id-new","session_key":"k","errcode":0,"errmsg":"ok"}`, func() {
		svc, recorder, userRepo, _, _, _ := newTestService(t)
		userRepo.onGetUserByWeChatID = func(ctx context.Context, wechatID string) (*userDB.User, error) {
			return nil, dbutil.ErrNotFound
		}
		var created *userDB.User
		userRepo.onCreateUser = func(ctx context.Context, u *userDB.User) error {
			created = u
			u.ID = 9
			return nil
		}

		resp, err := svc.WeChatLogin(context.Background(), "login-code", "", "")
		require.NoError(t, err)
		require.True(t, resp.IsNew, "未注册用户应自动注册")
		require.NotNil(t, created)
		require.Equal(t, "open-id-new", *created.WeChatID)
		require.Nil(t, created.Password, "微信自动注册用户无密码")
		require.True(t, resp.UserInfo.Username == created.Username)

		lg := recorder.lastLogin()
		require.NotNil(t, lg)
		require.Equal(t, oplog.LoginTypeRegister, lg.LoginType)
	})
}

func TestWeChatLoginAutoRegisterRetriesOnDuplicate(t *testing.T) {
	withWechatServer(t, `{"openid":"open-id-dup","session_key":"k","errcode":0,"errmsg":"ok"}`, func() {
		svc, _, userRepo, _, _, _ := newTestService(t)
		userRepo.onGetUserByWeChatID = func(ctx context.Context, wechatID string) (*userDB.User, error) {
			return nil, dbutil.ErrNotFound
		}
		createCalls := 0
		userRepo.onCreateUser = func(ctx context.Context, u *userDB.User) error {
			createCalls++
			if createCalls == 1 {
				return gorm.ErrDuplicatedKey // 用户名冲突，触发重试改名
			}
			u.ID = 10
			return nil
		}

		resp, err := svc.WeChatLogin(context.Background(), "login-code", "", "")
		require.NoError(t, err)
		require.True(t, resp.IsNew)
		require.GreaterOrEqual(t, createCalls, 2, "首次冲突后应重试创建")
	})
}

// TestWeChatLoginQueryFailureDoesNotRegister 查询用户失败不得降级为「用户不存在」。
// 回归：任意 error（含 DB 超时）都走自动注册分支，会为同一 openid 建出第二个账号（数据分裂）。
func TestWeChatLoginQueryFailureDoesNotRegister(t *testing.T) {
	withWechatServer(t, `{"openid":"open-id-1","session_key":"k","errcode":0,"errmsg":"ok"}`, func() {
		svc, _, userRepo, _, _, _ := newTestService(t)
		userRepo.onGetUserByWeChatID = func(ctx context.Context, wechatID string) (*userDB.User, error) {
			return nil, errors.New("db connection reset")
		}
		userRepo.onCreateUser = func(ctx context.Context, u *userDB.User) error {
			t.Error("查询失败时不得创建用户")
			return nil
		}

		_, err := svc.WeChatLogin(context.Background(), "login-code", "", "")
		require.ErrorContains(t, err, "查询微信用户失败")
	})
}

func TestWeChatLoginEmptyOpenID(t *testing.T) {
	withWechatServer(t, `{"openid":"","session_key":"k","errcode":0,"errmsg":"ok"}`, func() {
		svc, _, _, _, _, _ := newTestService(t)
		_, err := svc.WeChatLogin(context.Background(), "login-code", "", "")
		require.EqualError(t, err, "获取 openid 失败")
	})
}

func TestWeChatLoginWechatError(t *testing.T) {
	withWechatServer(t, `{"errcode":40029,"errmsg":"invalid code"}`, func() {
		svc, _, _, _, _, _ := newTestService(t)
		_, err := svc.WeChatLogin(context.Background(), "bad-code", "", "")
		require.ErrorContains(t, err, "微信登录失败")
		require.ErrorContains(t, err, "invalid code")
	})
}

func TestWeChatLoginConfigMissing(t *testing.T) {
	weChatConfig = WeChatMiniConfig{} // 未初始化配置
	svc, _, _, _, _, _ := newTestService(t)

	_, err := svc.WeChatLogin(context.Background(), "code", "", "")
	require.ErrorContains(t, err, "微信登录失败")
	require.ErrorContains(t, err, "配置未设置")
}

func TestBindWeChatSuccess(t *testing.T) {
	withWechatServer(t, `{"openid":"open-id-1","session_key":"k","errcode":0,"errmsg":"ok"}`, func() {
		svc, _, userRepo, _, _, _ := newTestService(t)
		var updated *string
		userRepo.onUpdateWeChatID = func(ctx context.Context, userID int, wechatID *string) error {
			updated = wechatID
			return nil
		}

		require.NoError(t, svc.BindWeChat(context.Background(), "5", "login-code"))
		require.NotNil(t, updated)
		require.Equal(t, "open-id-1", *updated)
	})
}

func TestBindWeChatWechatError(t *testing.T) {
	withWechatServer(t, `{"errcode":40029,"errmsg":"invalid code"}`, func() {
		svc, _, _, _, _, _ := newTestService(t)
		err := svc.BindWeChat(context.Background(), "5", "bad-code")
		require.ErrorContains(t, err, "获取微信信息失败")
	})
}

func TestBindWeChatInvalidUserID(t *testing.T) {
	withWechatServer(t, `{"openid":"open-id-1","session_key":"k","errcode":0,"errmsg":"ok"}`, func() {
		svc, _, _, _, _, _ := newTestService(t)
		err := svc.BindWeChat(context.Background(), "abc", "login-code")
		require.ErrorContains(t, err, "用户ID无效")
	})
}
