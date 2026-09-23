package application

import (
	"context"
	"errors"
	"net/url"
	"testing"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/credential"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/dbutil"
	"github.com/domye/campus/pkg/operationoutcome"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	"github.com/stretchr/testify/require"
)

var networkTestCreds = credential.SystemCredsMap{"vpncas": {Account: "stu", Password: "secret"}}

func ctxWithCreds() context.Context {
	return credential.WithSystemCredsMap(context.Background(), networkTestCreds)
}

// TestMain 初始化配置：解密/加密子系统密码依赖 config.GetConfig()，未初始化会失败。
func TestMain(m *testing.M) {
	config.SetForTesting(config.Config{
		Database: config.DatabaseConfig{SysPasswordEncryptKey: "test-network-key"},
	})
	m.Run()
}

// encryptPwd 用真实加密实现生成密文，保证 resolveVpnCreds 走真实解密路径。
func encryptPwd(t *testing.T, plain string) string {
	t.Helper()
	enc, err := credential.EncryptSysPassword(plain)
	require.NoError(t, err)
	return enc
}

// assertAppError 断言错误为指定错误码的 AppError。
func assertAppError(t *testing.T, err error, code apperror.ErrorCode) {
	t.Helper()
	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, code, appErr.Code)
}

// stubVpnSessMgr VPN 会话管理器替身，校园网业务仅使用 DrComRequest。
type stubVpnSessMgr struct {
	drcomFunc func(method, path string, q url.Values) ([]byte, error)
}

func (s *stubVpnSessMgr) EnsureSession(context.Context, string, string, string) (map[string]string, error) {
	return nil, nil
}

func (s *stubVpnSessMgr) SyncCookies(context.Context, string, string, string, map[string]string, string, string, string) map[string]string {
	return nil
}

func (s *stubVpnSessMgr) ForceSyncCookies(context.Context, string, string, string, map[string]string, string, string, string) map[string]string {
	return nil
}

func (s *stubVpnSessMgr) GetLocation(context.Context, map[string]string, string) (string, error) {
	return "", nil
}

func (s *stubVpnSessMgr) LoginAndSync(context.Context, vpncasApp.LoginSyncRequest) (map[string]string, error) {
	return nil, nil
}

func (s *stubVpnSessMgr) ProxyRaw(context.Context, string, string, map[string]string, map[string]string, map[string]string) ([]byte, error) {
	return nil, nil
}

func (s *stubVpnSessMgr) Proxy(context.Context, vpncasApp.VpnProxyRequest) ([]byte, error) {
	return nil, nil
}

func (s *stubVpnSessMgr) LoginVPN(context.Context, string, string) (map[string]string, error) {
	return nil, nil
}

func (s *stubVpnSessMgr) LoginJwxtApp(context.Context, string, string) (string, error) {
	return "", nil
}

func (s *stubVpnSessMgr) JwxtAppRequest(context.Context, string, string, string, url.Values, string) ([]byte, error) {
	return nil, nil
}

func (s *stubVpnSessMgr) LoginDrCom(context.Context, string, string) (map[string]string, error) {
	return nil, nil
}

func (s *stubVpnSessMgr) DrComRequest(_ context.Context, _, _, _, method, path string, q url.Values) ([]byte, error) {
	return s.drcomFunc(method, path, q)
}

func (s *stubVpnSessMgr) DrComMutationRequest(_ context.Context, _, _, _, method, path string, q url.Values) ([]byte, error) {
	return s.drcomFunc(method, path, q)
}

func (s *stubVpnSessMgr) FreshCookies(context.Context, string, string, string) (map[string]string, error) {
	return nil, nil
}

func (s *stubVpnSessMgr) SaveCookiesWithCode(context.Context, string, string, map[string]string) error {
	return nil
}

func (s *stubVpnSessMgr) DeleteCredential(context.Context, string, string) error {
	return nil
}

var _ vpncasApp.VpnSessionManager = (*stubVpnSessMgr)(nil)

// stubExtUserRepo 外部系统用户仓库替身，校园网业务仅使用 GetSysUserByUserID。
type stubExtUserRepo struct {
	user *extSysUserDB.SysUser
	err  error
}

func (r *stubExtUserRepo) GetSysUserByUserID(context.Context, string, string) (*extSysUserDB.SysUser, error) {
	return r.user, r.err
}

func (r *stubExtUserRepo) DeleteSysUser(context.Context, string, string) error { return nil }
func (r *stubExtUserRepo) ListSysUsersByUserID(context.Context, string) ([]extSysUserDB.SysUser, error) {
	return nil, nil
}
func (r *stubExtUserRepo) UpsertSysUser(context.Context, string, string, string, string) error {
	return nil
}
func (r *stubExtUserRepo) GetSysUserByUsername(context.Context, string, string) (*extSysUserDB.SysUser, error) {
	return nil, nil
}
func (r *stubExtUserRepo) UpdateVpnEnabled(context.Context, string, string, *bool) error { return nil }

var _ extSysUserDB.ExtUserRepoInterface = (*stubExtUserRepo)(nil)

// stubSysCredRepo 凭证仓库替身，校园网 Service 不消费凭证缓存，返回零值即可。
type stubSysCredRepo struct{}

func (f *stubSysCredRepo) Get(context.Context, string, string) (*extSysUserCache.SysCredential, error) {
	return nil, nil
}

func (f *stubSysCredRepo) All(context.Context, string) (extSysUserCache.SysCredentials, error) {
	return nil, nil
}

func (f *stubSysCredRepo) Set(context.Context, string, string, string) error { return nil }
func (f *stubSysCredRepo) Delete(context.Context, string, string) error      { return nil }
func (f *stubSysCredRepo) GetElectricityCredential(context.Context) (map[string]string, error) {
	return nil, nil
}
func (f *stubSysCredRepo) SetElectricityCredential(context.Context, map[string]string) error {
	return nil
}

var _ extSysUserCache.SysCredentialRepoInterface = (*stubSysCredRepo)(nil)

// newNetworkService 构造校园网服务（使用真实 NewService 覆盖构造路径）。
func newNetworkService(user *extSysUserDB.SysUser, userErr error, drcom func(method, path string, q url.Values) ([]byte, error)) *Service {
	return NewService(&stubVpnSessMgr{drcomFunc: drcom}, credential.NewResolver(&stubExtUserRepo{user: user, err: userErr}), &stubSysCredRepo{})
}

// ---------- resolveVpnCreds ----------

func TestResolveVpnCredsSuccess(t *testing.T) {
	svc := newNetworkService(&extSysUserDB.SysUser{Username: "stu", Password: encryptPwd(t, "secret")}, nil, nil)

	user, pass, err := svc.credResolver.ResolveByUserID(ctxWithCreds(), "u1", extSysUserCache.VpnCasSysCode, "智慧校园未绑定，请先绑定智慧校园账号")

	require.NoError(t, err)
	require.Equal(t, "stu", user)
	require.Equal(t, "secret", pass)
}

func TestResolveVpnCredsNotBound(t *testing.T) {
	svc := newNetworkService(nil, dbutil.ErrNotFound, nil)

	_, _, err := svc.credResolver.ResolveByUserID(context.Background(), "u1", extSysUserCache.VpnCasSysCode, "智慧校园未绑定，请先绑定智慧校园账号")

	assertAppError(t, err, apperror.ErrCodeNotBound)
}

// ---------- GetAccountStatus ----------

func TestGetAccountStatusSuccess(t *testing.T) {
	svc := newNetworkService(&extSysUserDB.SysUser{Username: "stu", Password: encryptPwd(t, "secret")}, nil,
		func(method, path string, q url.Values) ([]byte, error) {
			require.Equal(t, "GET", method)
			require.Equal(t, "/Self/dashboard", path)
			return []byte(`<html><body><dl><dd>已用时长</dd><dt>13 <small class="unit">分钟</small></dt></dl><dl><dd>已用流量</dd><dt>22 <small class="unit">M</small></dt></dl></body></html>`), nil
		})

	status, err := svc.GetAccountStatus(ctxWithCreds(), "u1")

	require.NoError(t, err)
	require.Equal(t, "22", status.UsedTraffic)
	require.Equal(t, "13", status.UsedMinutes)
}

func TestGetAccountStatusUpstreamError(t *testing.T) {
	svc := newNetworkService(&extSysUserDB.SysUser{Username: "stu", Password: encryptPwd(t, "secret")}, nil,
		func(method, path string, q url.Values) ([]byte, error) {
			return nil, errors.New("upstream down")
		})

	_, err := svc.GetAccountStatus(ctxWithCreds(), "u1")

	assertAppError(t, err, apperror.ErrCodeUpstreamError)
}

func TestGetAccountStatusParseError(t *testing.T) {
	// dashboard 无 useFlow/useTime 字段 → 解析结果为空 → 上抛解析失败。
	svc := newNetworkService(&extSysUserDB.SysUser{Username: "stu", Password: encryptPwd(t, "secret")}, nil,
		func(method, path string, q url.Values) ([]byte, error) {
			return []byte(`<html>普通页面</html>`), nil
		})

	_, err := svc.GetAccountStatus(ctxWithCreds(), "u1")

	assertAppError(t, err, apperror.ErrCodeUpstreamError)
}

// ---------- GetLoginHistory ----------

func TestGetLoginHistorySuccess(t *testing.T) {
	svc := newNetworkService(&extSysUserDB.SysUser{Username: "stu", Password: encryptPwd(t, "secret")}, nil,
		func(method, path string, q url.Values) ([]byte, error) {
			require.Equal(t, "/Self/dashboard/getLoginHistory", path)
			require.Equal(t, "asc", q.Get("order"))
			return []byte(`[[1700000000000,1700003600000,"10.0.0.1","AA:BB:CC:DD:EE:FF",60,1024.5,"包月",0.5,null,"#PC","PC",1]]`), nil
		})

	items, err := svc.GetLoginHistory(ctxWithCreds(), "u1")

	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, "10.0.0.1", items[0].IP)
	require.Equal(t, "PC", items[0].Terminal)
}

func TestGetLoginHistoryUpstreamError(t *testing.T) {
	svc := newNetworkService(&extSysUserDB.SysUser{Username: "stu", Password: encryptPwd(t, "secret")}, nil,
		func(method, path string, q url.Values) ([]byte, error) {
			return nil, errors.New("upstream down")
		})

	_, err := svc.GetLoginHistory(ctxWithCreds(), "u1")

	assertAppError(t, err, apperror.ErrCodeUpstreamError)
}

func TestGetLoginHistoryParseError(t *testing.T) {
	// 非法 JSON → 解析失败 → 内部错误。
	svc := newNetworkService(&extSysUserDB.SysUser{Username: "stu", Password: encryptPwd(t, "secret")}, nil,
		func(method, path string, q url.Values) ([]byte, error) {
			return []byte(`not-json`), nil
		})

	_, err := svc.GetLoginHistory(ctxWithCreds(), "u1")

	assertAppError(t, err, apperror.ErrCodeInternal)
}

// ---------- GetOnlineDevices ----------

func TestGetOnlineDevicesSuccess(t *testing.T) {
	svc := newNetworkService(&extSysUserDB.SysUser{Username: "stu", Password: encryptPwd(t, "secret")}, nil,
		func(method, path string, q url.Values) ([]byte, error) {
			require.Equal(t, "/Self/dashboard/getOnlineList", path)
			return []byte(`[{"brasid":"2","downFlow":"1000","hostName":"PC-01","ip":"10.0.0.2","loginTime":"2026-08-03 10:00:00","mac":"112233445566","sessionId":"1","terminalType":"#PC","upFlow":"500","useTime":"7200","userId":1}]`), nil
		})

	devices, err := svc.GetOnlineDevices(ctxWithCreds(), "u1")

	require.NoError(t, err)
	require.Len(t, devices, 1)
	require.Equal(t, "10.0.0.2", devices[0].IP)
	require.Equal(t, "PC-01", devices[0].HostName)
}

func TestGetOnlineDevicesParseError(t *testing.T) {
	svc := newNetworkService(&extSysUserDB.SysUser{Username: "stu", Password: encryptPwd(t, "secret")}, nil,
		func(method, path string, q url.Values) ([]byte, error) {
			return []byte(`not-json`), nil
		})

	_, err := svc.GetOnlineDevices(ctxWithCreds(), "u1")

	assertAppError(t, err, apperror.ErrCodeInternal)
}

// ---------- GetBoundDevices ----------

func TestGetBoundDevicesSuccess(t *testing.T) {
	body := `<html><body>我的设备
		<div class="card">
			<span class="label">MAC 地址</span><span class="value">AA:BB:CC:DD:EE:FF</span>
			<span class="label">终端信息</span><span class="value">Windows 11</span>
			<span class="label">最近登录时间</span><span class="value">2026-08-03 10:30</span>
			<span class="label">最近登录 IP</span><span class="value">10.0.0.9</span>
		</div>
	</body></html>`
	svc := newNetworkService(&extSysUserDB.SysUser{Username: "stu", Password: encryptPwd(t, "secret")}, nil,
		func(method, path string, q url.Values) ([]byte, error) {
			require.Equal(t, "/Self/service/myMac", path)
			return []byte(body), nil
		})

	devices, err := svc.GetBoundDevices(ctxWithCreds(), "u1")

	require.NoError(t, err)
	require.Len(t, devices, 1)
	require.Equal(t, "AA:BB:CC:DD:EE:FF", devices[0].MAC)
	require.Equal(t, "Windows 11", devices[0].Terminal)
}

func TestGetBoundDevicesParseError(t *testing.T) {
	// 响应既无设备卡片也非 myMac 页面 → 解析失败。
	svc := newNetworkService(&extSysUserDB.SysUser{Username: "stu", Password: encryptPwd(t, "secret")}, nil,
		func(method, path string, q url.Values) ([]byte, error) {
			return []byte(`<html>错误页</html>`), nil
		})

	_, err := svc.GetBoundDevices(ctxWithCreds(), "u1")

	assertAppError(t, err, apperror.ErrCodeUpstreamError)
}

// ---------- isMyMacPage ----------

func TestIsMyMacPage(t *testing.T) {
	require.True(t, isMyMacPage([]byte(`<html>我的设备</html>`)))
	require.True(t, isMyMacPage([]byte(`var macList = []`)))
	require.False(t, isMyMacPage([]byte(`<html>普通页面</html>`)))
	require.False(t, isMyMacPage(nil))
}

// ---------- ForceOffline outcome certainty ----------

func TestForceOfflineTransportFailureIsEffectUnknown(t *testing.T) {
	svc := newNetworkService(&extSysUserDB.SysUser{Username: "stu", Password: encryptPwd(t, "secret")}, nil,
		func(method, path string, q url.Values) ([]byte, error) {
			require.Equal(t, "GET", method)
			require.Equal(t, "/Self/dashboard/tooffline", path)
			return nil, operationoutcome.MarkEffectUnknown(errors.New("response lost after dispatch"))
		})

	_, err := svc.ForceOffline(ctxWithCreds(), "u1", "session-1")

	assertAppError(t, err, apperror.ErrCodeUpstreamEffectUnknown)
	require.True(t, operationoutcome.IsEffectUnknown(err))
}

func TestForceOfflineMalformedResponseIsEffectUnknown(t *testing.T) {
	svc := newNetworkService(&extSysUserDB.SysUser{Username: "stu", Password: encryptPwd(t, "secret")}, nil,
		func(method, path string, q url.Values) ([]byte, error) {
			return []byte(`<html>unexpected response after mutation dispatch</html>`), nil
		})

	_, err := svc.ForceOffline(ctxWithCreds(), "u1", "session-1")

	assertAppError(t, err, apperror.ErrCodeUpstreamEffectUnknown)
	require.True(t, operationoutcome.IsEffectUnknown(err))
}

func TestForceOfflineExplicitFalseIsKnownOutcome(t *testing.T) {
	svc := newNetworkService(&extSysUserDB.SysUser{Username: "stu", Password: encryptPwd(t, "secret")}, nil,
		func(method, path string, q url.Values) ([]byte, error) {
			return []byte(`{"success":false}`), nil
		})

	result, err := svc.ForceOffline(ctxWithCreds(), "u1", "session-1")

	require.NoError(t, err)
	require.NotNil(t, result)
	require.False(t, result.Success)
}
