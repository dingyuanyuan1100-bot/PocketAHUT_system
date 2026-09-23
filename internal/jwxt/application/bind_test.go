package application

import (
	"context"
	"errors"
	"testing"

	"github.com/domye/campus/internal/credential"
	jwxtDomain "github.com/domye/campus/internal/jwxt/domain"
	"github.com/domye/campus/internal/shared/oplog"
	"github.com/domye/campus/pkg/apperror"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	"github.com/stretchr/testify/require"
)

// stubVpnAdapter VPN 登录 adapter 替身。
type stubVpnAdapter struct {
	cookies map[string]string
	err     error
}

func (a *stubVpnAdapter) LoginVPN(_ context.Context, _, _, _, _, _ string) (map[string]string, error) {
	return a.cookies, a.err
}

func (a *stubVpnAdapter) JwxtRequest(_ context.Context, _ jwxtDomain.JwxtProxyRequest) ([]byte, error) {
	return nil, nil
}

// TestBindJwxt_ForceVpn 全局强制 VPN：只走 VPN 登录并保存绑定。
func TestBindJwxt_ForceVpn(t *testing.T) {
	g := &stubJwxtGateway{}
	vpn := &stubVpnSessionManager{loginVPNCookies: map[string]string{"JSESSIONID": "vpn-session"}}
	repo := newStubExtUserRepo()
	// vpnLogin 需要解析 VPN 凭证，注入绑定记录
	repo.add(&extSysUserDB.SysUser{UserID: "u1", SysCode: extSysUserCache.VpnCasSysCode, Username: "20260001"})
	adapter := &stubVpnAdapter{cookies: map[string]string{"JSESSIONID": "vpn-session"}}
	svc := NewService(g, vpn, adapter, nil, credential.NewResolver(repo), newStubSysCredRepo(), &stubJwxtCache{}, true, oplog.NewRecorder())

	resp, err := svc.BindJwxt(testCtx(jwxtAndVpnCreds("20260001", "pass123", "20260001", "vpnpass")), "u1", "20260001", "pass123")
	require.NoError(t, err)
	require.Equal(t, extSysUserCache.JwxtSysCode, resp.SysCode)
	require.Equal(t, "20260001", resp.Username)

	// 密码不再落库（凭证由前端设备持有）
	_, err = repo.GetSysUserByUserID(context.Background(), "u1", extSysUserCache.JwxtSysCode)
	require.Error(t, err, "密码不再写入 DB")
}

// TestBindJwxt_ForceVpnNoManager 强制 VPN 但未初始化 VPN 服务时报错。
func TestBindJwxt_ForceVpnNoManager(t *testing.T) {
	g := &stubJwxtGateway{}
	repo := newStubExtUserRepo()
	svc := NewService(g, nil, nil, nil, credential.NewResolver(repo), newStubSysCredRepo(), &stubJwxtCache{}, true, oplog.NewRecorder())

	_, err := svc.BindJwxt(testCtx(jwxtAndVpnCreds("20260001", "pass123", "20260001", "vpnpass")), "u1", "20260001", "pass123")
	require.Error(t, err)
}

// TestBindJwxt_VpnPreferred 已有 VPN 绑定时优先 VPN 登录。
func TestBindJwxt_VpnPreferred(t *testing.T) {
	g := &stubJwxtGateway{}
	vpn := &stubVpnSessionManager{loginVPNCookies: map[string]string{"JSESSIONID": "vpn-session"}}
	repo := newStubExtUserRepo()
	// 预置 VPN 绑定（VPN 记录 Username 需与教务账号一致，resolveVPNCreds 按教务账号查询）
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.VpnCasSysCode,
		Username: "20260001", Password: encryptPwd(t, "vpnpass"),
	})
	adapter := &stubVpnAdapter{cookies: map[string]string{"JSESSIONID": "vpn-session"}}
	svc := NewService(g, vpn, adapter, nil, credential.NewResolver(repo), newStubSysCredRepo(), &stubJwxtCache{}, false, oplog.NewRecorder())

	resp, err := svc.BindJwxt(testCtx(jwxtAndVpnCreds("20260001", "pass123", "20260001", "vpnpass")), "u1", "20260001", "pass123")
	require.NoError(t, err)
	require.Equal(t, "20260001", resp.Username)

	require.Equal(t, int64(0), g.loginCalls.Load(), "VPN 登录成功不应回退直连")
}

// TestBindJwxt_VpnLoginFailFallbackDirect VPN 登录失败（密码过期）时清除 VPN 残留并回退直连。
func TestBindJwxt_VpnLoginFailFallbackDirect(t *testing.T) {
	g := &stubJwxtGateway{loginCookies: map[string]string{"JSESSIONID": "direct-session"}}
	vpn := &stubVpnSessionManager{loginVPNErr: errors.New("vpn login failed")}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.VpnCasSysCode,
		Username: "20260001", Password: encryptPwd(t, "vpnpass"),
	})
	cred := newStubSysCredRepo()
	svc := NewService(g, vpn, nil, nil, credential.NewResolver(repo), cred, &stubJwxtCache{}, false, oplog.NewRecorder())

	resp, err := svc.BindJwxt(testCtx(jwxtAndVpnCreds("20260001", "pass123", "20260001", "vpnpass")), "u1", "20260001", "pass123")
	require.NoError(t, err)
	require.Equal(t, "20260001", resp.Username)
	require.Equal(t, int64(1), g.loginCalls.Load(), "VPN 失败后应回退直连登录")

	// VPN 残留凭证应被清除，避免下次优先重试
	stored, err := cred.Get(context.Background(), "20260001", extSysUserCache.VpnCasSysCode)
	require.NoError(t, err)
	require.Nil(t, stored)
}

// TestBindJwxt_DirectOnly 无 VPN 绑定时直接走教务登录。
func TestBindJwxt_DirectOnly(t *testing.T) {
	g := &stubJwxtGateway{loginCookies: map[string]string{"JSESSIONID": "direct-session"}}
	vpn := &stubVpnSessionManager{}
	repo := newStubExtUserRepo()
	svc := NewService(g, vpn, nil, nil, credential.NewResolver(repo), newStubSysCredRepo(), &stubJwxtCache{}, false, oplog.NewRecorder())

	resp, err := svc.BindJwxt(testCtx(jwxtAndVpnCreds("20260001", "pass123", "20260001", "vpnpass")), "u1", "20260001", "pass123")
	require.NoError(t, err)
	require.Equal(t, "20260001", resp.Username)
	require.Equal(t, int64(1), g.loginCalls.Load())
}

// TestBindJwxt_DirectLoginFailed 直连登录失败返回 LOGIN_FAILED。
func TestBindJwxt_DirectLoginFailed(t *testing.T) {
	g := &stubJwxtGateway{loginErr: errors.New("bad creds")}
	vpn := &stubVpnSessionManager{}
	repo := newStubExtUserRepo()
	svc := NewService(g, vpn, nil, nil, credential.NewResolver(repo), newStubSysCredRepo(), &stubJwxtCache{}, false, oplog.NewRecorder())

	_, err := svc.BindJwxt(testCtx(jwxtAndVpnCreds("20260001", "pass123", "20260001", "vpnpass")), "u1", "20260001", "pass123")
	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, apperror.ErrCodeLoginFailed, appErr.Code)
}

// TestBindJwxt_CancelledCtx 上下文取消时返回错误。
func TestBindJwxt_CancelledCtx(t *testing.T) {
	g := &stubJwxtGateway{}
	svc := newDirectService(g, newStubExtUserRepo(), newStubSysCredRepo(), &stubJwxtCache{})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := svc.BindJwxt(ctx, "u1", "20260001", "pass123")
	require.Error(t, err)
}

// TestFinalizeBind_PersistError 密码不再落库，DB 错误不影响绑定。
func TestFinalizeBind_PersistError(t *testing.T) {
	g := &stubJwxtGateway{}
	repo := &stubExtUserRepo{byUserID: make(map[string]*extSysUserDB.SysUser), byUser: make(map[string]*extSysUserDB.SysUser)}
	repo.upsertErr = errors.New("db down")
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{})

	resp, err := svc.finalizeBind(context.Background(), "u1", "20260001", "pass123", map[string]string{"JSESSIONID": "s"})
	require.NoError(t, err)
	require.NotNil(t, resp)
}

// TestVpnLogin_NoManager 直连模式下 vpnLogin 报错。
func TestVpnLogin_NoManager(t *testing.T) {
	svc := newDirectService(&stubJwxtGateway{}, newStubExtUserRepo(), newStubSysCredRepo(), &stubJwxtCache{})
	_, err := svc.vpnLogin(testCtx(vpnCreds("20260001", "pass")), "u1", "20260001", "pass")
	require.Error(t, err)
}

// TestVpnLogin_Success VPN 登录返回 cookies。
func TestVpnLogin_Success(t *testing.T) {
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{UserID: "20260001", SysCode: extSysUserCache.VpnCasSysCode, Username: "20260001"})
	adapter := &stubVpnAdapter{cookies: map[string]string{"JSESSIONID": "s"}}
	svc := &Service{credResolver: credential.NewResolver(repo), vpnAdapter: adapter}
	cookies, err := svc.vpnLogin(testCtx(vpnCreds("20260001", "pass")), "u1", "20260001", "pass")
	require.NoError(t, err)
	require.Equal(t, "s", cookies["JSESSIONID"])
}
