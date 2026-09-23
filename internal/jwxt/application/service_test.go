package application

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/shared/oplog"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/dbutil"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	jwxtCache "github.com/domye/campus/storage/redis/jwxt"
	"github.com/stretchr/testify/require"
)

// TestMain 初始化配置：解密/加密子系统密码依赖 config.GetConfig()，未初始化会 os.Exit(1)。
func TestMain(m *testing.M) {
	config.SetForTesting(config.Config{
		Database: config.DatabaseConfig{SysPasswordEncryptKey: "test-jwxt-key"},
	})
	m.Run()
}

// encryptPwd 用真实加密实现生成密文，保证 decryptJwxtCreds 走真实解密路径。
func encryptPwd(t *testing.T, plain string) string {
	t.Helper()
	enc, err := credential.EncryptSysPassword(plain)
	require.NoError(t, err)
	return enc
}

// ---------- JwxtGateway stub ----------

// stubJwxtGateway 可配置的教务网关替身，记录调用次数。
type stubJwxtGateway struct {
	loginCookies map[string]string // JwxtLogin 返回的 cookies
	loginErr     error
	doFunc       func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error)
	loginCalls   atomic.Int64
	doCalls      atomic.Int64
}

func (g *stubJwxtGateway) JwxtLogin(_ context.Context, _, _ string) (map[string]string, error) {
	g.loginCalls.Add(1)
	return g.loginCookies, g.loginErr
}

func (g *stubJwxtGateway) DoRequest(_ context.Context, cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
	g.doCalls.Add(1)
	return g.doFunc(cookies, method, path, params)
}

func (g *stubJwxtGateway) Logout(context.Context, map[string]string) error { return nil }

var _ JwxtGateway = (*stubJwxtGateway)(nil)

// ---------- VpnAdapter / VpnAppAdapter stubs ----------

type stubVpnAppAdapter struct {
	token      string
	tokenErr   error
	body       []byte
	bodyErr    error
	tokenFn    func(ctx context.Context, vpnUser, vpnPass string) (string, error)
	loginCalls atomic.Int64
}

func (a *stubVpnAppAdapter) LoginJwxtApp(ctx context.Context, userID, vpnUser, vpnPass string) (string, error) {
	a.loginCalls.Add(1)
	if a.tokenFn != nil {
		return a.tokenFn(ctx, vpnUser, vpnPass)
	}
	return a.token, a.tokenErr
}

func (a *stubVpnAppAdapter) JwxtAppRequest(_ context.Context, _, _, _, _ string, _ url.Values, _ string) ([]byte, error) {
	return a.body, a.bodyErr
}

// ---------- VpnSessionManager stub ----------

// stubVpnSessionManager 可配置的 VPN 会话管理器替身。
type stubVpnSessionManager struct {
	ensureCookies     map[string]string
	ensureErr         error
	proxyFunc         func(req vpncasApp.VpnProxyRequest) ([]byte, error)
	loginVPNCookies   map[string]string
	loginVPNErr       error
	loginJwxtAppToken string
	loginJwxtAppErr   error
	appRequestBody    []byte
	appRequestErr     error
	lastProxyReq      vpncasApp.VpnProxyRequest
	lastRawForm       map[string]string
	proxyCalls        atomic.Int64
}

func (v *stubVpnSessionManager) EnsureSession(context.Context, string, string, string) (map[string]string, error) {
	return v.ensureCookies, v.ensureErr
}

func (v *stubVpnSessionManager) SyncCookies(context.Context, string, string, string, map[string]string, string, string, string) map[string]string {
	return v.ensureCookies
}

func (v *stubVpnSessionManager) ForceSyncCookies(context.Context, string, string, string, map[string]string, string, string, string) map[string]string {
	return v.ensureCookies
}

func (v *stubVpnSessionManager) GetLocation(context.Context, map[string]string, string) (string, error) {
	return "", nil
}

func (v *stubVpnSessionManager) ProxyRaw(_ context.Context, _, _ string, _ map[string]string, formBody, _ map[string]string) ([]byte, error) {
	v.lastRawForm = formBody
	return nil, nil
}

func (v *stubVpnSessionManager) Proxy(_ context.Context, req vpncasApp.VpnProxyRequest) ([]byte, error) {
	v.proxyCalls.Add(1)
	v.lastProxyReq = req
	if v.proxyFunc != nil {
		return v.proxyFunc(req)
	}
	return []byte("proxy-ok"), nil
}

func (v *stubVpnSessionManager) LoginVPN(context.Context, string, string) (map[string]string, error) {
	return v.loginVPNCookies, v.loginVPNErr
}

func (v *stubVpnSessionManager) LoginJwxtApp(context.Context, string, string) (string, error) {
	return v.loginJwxtAppToken, v.loginJwxtAppErr
}

func (v *stubVpnSessionManager) JwxtAppRequest(context.Context, string, string, string, url.Values, string) ([]byte, error) {
	return v.appRequestBody, v.appRequestErr
}

func (v *stubVpnSessionManager) LoginDrCom(context.Context, string, string) (map[string]string, error) {
	return nil, nil
}

func (v *stubVpnSessionManager) DrComRequest(context.Context, string, string, string, string, url.Values) ([]byte, error) {
	return nil, nil
}

func (v *stubVpnSessionManager) FreshCookies(context.Context, string, string, string) (map[string]string, error) {
	return v.ensureCookies, v.ensureErr
}

func (v *stubVpnSessionManager) SaveCookiesWithCode(context.Context, string, string, map[string]string) error {
	return nil
}

func (v *stubVpnSessionManager) DeleteCredential(context.Context, string, string) error {
	return nil
}

func (v *stubVpnSessionManager) LoginAndSync(context.Context, vpncasApp.LoginSyncRequest) (map[string]string, error) {
	return nil, nil
}

var _ vpncasApp.VpnSessionManager = (*stubVpnSessionManager)(nil)

// ---------- ExtUserRepoInterface stub ----------

// stubExtUserRepo 按 (userID, sysCode) 存储绑定记录的内存替身。
type stubExtUserRepo struct {
	mu          sync.Mutex
	byUserID    map[string]*extSysUserDB.SysUser // key: userID|sysCode
	byUser      map[string]*extSysUserDB.SysUser // key: username|sysCode
	upsertErr   error
	upsertCalls atomic.Int64
}

func newStubExtUserRepo() *stubExtUserRepo {
	return &stubExtUserRepo{
		byUserID: make(map[string]*extSysUserDB.SysUser),
		byUser:   make(map[string]*extSysUserDB.SysUser),
	}
}

func (r *stubExtUserRepo) add(user *extSysUserDB.SysUser) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byUserID[user.UserID+"|"+user.SysCode] = user
	r.byUser[user.Username+"|"+user.SysCode] = user
}

func (r *stubExtUserRepo) GetSysUserByUserID(_ context.Context, userID, sysCode string) (*extSysUserDB.SysUser, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if u, ok := r.byUserID[userID+"|"+sysCode]; ok {
		return u, nil
	}
	return nil, dbutil.ErrNotFound
}

func (r *stubExtUserRepo) GetSysUserByUsername(_ context.Context, username, sysCode string) (*extSysUserDB.SysUser, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if u, ok := r.byUser[username+"|"+sysCode]; ok {
		return u, nil
	}
	return nil, dbutil.ErrNotFound
}

func (r *stubExtUserRepo) UpsertSysUser(_ context.Context, userID, sysCode, username, password string) error {
	if r.upsertErr != nil {
		return r.upsertErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.upsertCalls.Add(1)
	u := &extSysUserDB.SysUser{UserID: userID, SysCode: sysCode, Username: username, Password: password}
	r.byUserID[userID+"|"+sysCode] = u
	r.byUser[username+"|"+sysCode] = u
	return nil
}

func (r *stubExtUserRepo) DeleteSysUser(context.Context, string, string) error { return nil }
func (r *stubExtUserRepo) ListSysUsersByUserID(context.Context, string) ([]extSysUserDB.SysUser, error) {
	return nil, nil
}
func (r *stubExtUserRepo) UpdateVpnEnabled(context.Context, string, string, *bool) error { return nil }

var _ extSysUserDB.ExtUserRepoInterface = (*stubExtUserRepo)(nil)

// ---------- SysCredentialRepoInterface stub ----------

// stubSysCredRepo 有状态的凭证仓库替身（key 为 userID|sysCode，token 为 JSON 序列化 cookies）。
type stubSysCredRepo struct {
	mu    sync.Mutex
	store map[string]*extSysUserCache.SysCredential
}

func newStubSysCredRepo() *stubSysCredRepo {
	return &stubSysCredRepo{store: make(map[string]*extSysUserCache.SysCredential)}
}

func (s *stubSysCredRepo) Get(_ context.Context, userID, sysCode string) (*extSysUserCache.SysCredential, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store[userID+"|"+sysCode], nil
}

func (s *stubSysCredRepo) Set(_ context.Context, userID, sysCode, token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.store[userID+"|"+sysCode] = &extSysUserCache.SysCredential{Token: token, UpdatedAt: time.Now().Unix()}
	return nil
}

func (s *stubSysCredRepo) Delete(_ context.Context, userID, sysCode string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.store, userID+"|"+sysCode)
	return nil
}

func (s *stubSysCredRepo) All(context.Context, string) (extSysUserCache.SysCredentials, error) {
	return nil, nil
}
func (s *stubSysCredRepo) GetElectricityCredential(context.Context) (map[string]string, error) {
	return nil, nil
}
func (s *stubSysCredRepo) SetElectricityCredential(context.Context, map[string]string) error {
	return nil
}

var _ extSysUserCache.SysCredentialRepoInterface = (*stubSysCredRepo)(nil)

// ---------- JwxtCacheRepoInterface stub ----------

// stubJwxtCache 可编程缓存替身，getErr 非 nil 表示 miss；命中时回填预置数据到 dest。
type stubJwxtCache struct {
	getErr       error
	setErr       error
	rankProof    *JwxtRankingProofResponse
	trainingPlan []JwxtTrainingPlanItem
	exams        []JwxtExamScheduleResponse
	textbooks    []JwxtTextbookItem
	getCalls     atomic.Int64
	setCalls     atomic.Int64
}

func (c *stubJwxtCache) GetExam(_ context.Context, _ string, _ string, dest any) error {
	c.getCalls.Add(1)
	if c.getErr != nil {
		return c.getErr
	}
	*(dest.(*[]JwxtExamScheduleResponse)) = c.exams
	return nil
}
func (c *stubJwxtCache) SetExam(context.Context, string, string, any, time.Duration) error {
	c.setCalls.Add(1)
	return c.setErr
}
func (c *stubJwxtCache) GetTrainingPlan(_ context.Context, _ string, dest any) error {
	c.getCalls.Add(1)
	if c.getErr != nil {
		return c.getErr
	}
	*(dest.(*[]JwxtTrainingPlanItem)) = c.trainingPlan
	return nil
}
func (c *stubJwxtCache) SetTrainingPlan(context.Context, string, any, time.Duration) error {
	c.setCalls.Add(1)
	return c.setErr
}
func (c *stubJwxtCache) GetTextbook(_ context.Context, _ string, _ string, dest any) error {
	c.getCalls.Add(1)
	if c.getErr != nil {
		return c.getErr
	}
	*(dest.(*[]JwxtTextbookItem)) = c.textbooks
	return nil
}
func (c *stubJwxtCache) SetTextbook(context.Context, string, string, any, time.Duration) error {
	c.setCalls.Add(1)
	return c.setErr
}
func (c *stubJwxtCache) GetRankingProof(_ context.Context, _ string, dest any) error {
	c.getCalls.Add(1)
	if c.getErr != nil {
		return c.getErr
	}
	*(dest.(*JwxtRankingProofResponse)) = *c.rankProof
	return nil
}
func (c *stubJwxtCache) SetRankingProof(context.Context, string, any, time.Duration) error {
	c.setCalls.Add(1)
	return c.setErr
}

func (c *stubJwxtCache) GetBuildingSchedule(_ context.Context, _, _, _ string, dest any) error {
	c.getCalls.Add(1)
	if c.getErr != nil {
		return c.getErr
	}
	return nil
}

func (c *stubJwxtCache) SetBuildingSchedule(context.Context, string, string, string, any, time.Duration) error {
	c.setCalls.Add(1)
	return c.setErr
}

var _ jwxtCache.JwxtCacheRepoInterface = (*stubJwxtCache)(nil)

// newDirectService 构造直连模式 Service（vpnSession=nil）。
func newDirectService(g *stubJwxtGateway, repo *stubExtUserRepo, cred *stubSysCredRepo, cache *stubJwxtCache) *Service {
	return NewService(g, nil, nil, nil, credential.NewResolver(repo), cred, cache, false, oplog.NewRecorder())
}

// testCtx 返回注入了凭证的 context。
func testCtx(credsMap credential.SystemCredsMap) context.Context {
	return credential.WithSystemCredsMap(context.Background(), credsMap)
}

func jwxtCreds(account, password string) credential.SystemCredsMap {
	return credential.SystemCredsMap{
		extSysUserCache.JwxtSysCode: {Account: account, Password: password},
	}
}

func vpnCreds(account, password string) credential.SystemCredsMap {
	return credential.SystemCredsMap{
		extSysUserCache.VpnCasSysCode: {Account: account, Password: password},
	}
}

func jwxtAndVpnCreds(jAcc, jPass, vAcc, vPass string) credential.SystemCredsMap {
	return credential.SystemCredsMap{
		extSysUserCache.JwxtSysCode:   {Account: jAcc, Password: jPass},
		extSysUserCache.VpnCasSysCode: {Account: vAcc, Password: vPass},
	}
}

// appJwxtCreds App 教务走 VPN 路径，需要 jwxt + vpncas 凭证。
func appJwxtCreds() credential.SystemCredsMap {
	return credential.SystemCredsMap{
		extSysUserCache.JwxtSysCode:   {Account: "20260001", Password: "pass"},
		extSysUserCache.VpnCasSysCode: {Account: "vpn_u", Password: "vpn_p"},
	}
}

// testJwxtBinding 已解析的 jwxt 绑定行（ensureSession 直连路径复用，账密走 legacy 明文兼容）。
func testJwxtBinding() *extSysUserDB.SysUser {
	return &extSysUserDB.SysUser{UserID: "u1", SysCode: extSysUserCache.JwxtSysCode, Username: "20260001", Password: "pass"}
}

// TestJwxtRequest_NotBound 未绑定教务时 JwxtRequest 返回 NOT_BOUND。
func TestJwxtRequest_NotBound(t *testing.T) {
	g := &stubJwxtGateway{}
	repo := newStubExtUserRepo()
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{})

	_, err := svc.JwxtRequest(context.Background(), "u1", "GET", "/kscj/cjcx_list", nil)
	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, apperror.ErrCodeNotBound, appErr.Code)
}

// TestJwxtRequest_DirectDispatch 直连模式请求应调用 JwxtGateway.DoRequest 并透传参数。
func TestJwxtRequest_DirectDispatch(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			require.Equal(t, "GET", method)
			require.Equal(t, "/kscj/cjcx_list", path)
			require.Equal(t, "2026-2027-1", params["kksj"])
			require.Equal(t, "s1", cookies["JSESSIONID"])
			return []byte("<html>grades</html>"), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{})

	body, err := svc.JwxtRequest(testCtx(jwxtCreds("20260001", "pass")), "u1", "GET", "/kscj/cjcx_list", map[string]string{"kksj": "2026-2027-1"})
	require.NoError(t, err)
	require.Equal(t, "<html>grades</html>", string(body))
}

// TestJwxtRequest_VpnEnabledDispatch 用户开启 VPN 且 vpnSession 非空时走 VPN 代理。
func TestJwxtRequest_VpnEnabledDispatch(t *testing.T) {
	g := &stubJwxtGateway{}
	vpn := &stubVpnSessionManager{}
	enabled := true
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"), VpnEnabled: &enabled,
	})
	// VPN 绑定：VPN 记录的 Username 需与教务账号一致（resolveVPNCreds 按教务账号查询）
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.VpnCasSysCode,
		Username: "20260001", Password: encryptPwd(t, "vpnpass"),
	})
	svc := NewService(g, vpn, NewJwxtAdapter(vpn), nil, credential.NewResolver(repo), newStubSysCredRepo(), &stubJwxtCache{}, false, oplog.NewRecorder())

	body, err := svc.JwxtRequest(testCtx(jwxtAndVpnCreds("20260001", "pass", "20260001", "vpnpass")), "u1", "GET", "xskb/xskb_list.do", map[string]string{"xnxqid": "2026-2027-1"})
	require.NoError(t, err)
	require.Equal(t, "proxy-ok", string(body))
	require.Equal(t, int64(1), vpn.proxyCalls.Load())

	// 校验 VPN URL：无前导 / 路径必须拼出 /jsxsd/xskb/xskb_list.do
	req := vpn.lastProxyReq
	require.Equal(t, "20260001", req.VpnUser)
	require.Contains(t, req.URL, "/jsxsd/xskb/xskb_list.do")
	require.Equal(t, "2026-2027-1", req.URL[strings.LastIndex(req.URL, "xnxqid=")+len("xnxqid="):])
}

// TestJwxtRequest_ForceVpn 全局强制 VPN 时直接走 VPN（不查教务绑定）。
func TestJwxtRequest_ForceVpn(t *testing.T) {
	g := &stubJwxtGateway{}
	vpn := &stubVpnSessionManager{}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.VpnCasSysCode,
		Username: "vpn1", Password: encryptPwd(t, "vpnpass"),
	})
	svc := NewService(g, vpn, NewJwxtAdapter(vpn), nil, credential.NewResolver(repo), newStubSysCredRepo(), &stubJwxtCache{}, true, oplog.NewRecorder())

	body, err := svc.JwxtRequest(testCtx(vpnCreds("vpn1", "vpnpass")), "u1", "GET", "dzqd/cjpmzmdy.do", map[string]string{"dyz": "0"})
	require.NoError(t, err)
	require.Equal(t, "proxy-ok", string(body))
	require.Contains(t, vpn.lastProxyReq.URL, "/jsxsd/dzqd/cjpmzmdy.do")
	require.Equal(t, "0", vpn.lastProxyReq.URL[strings.LastIndex(vpn.lastProxyReq.URL, "dyz=")+4:])
}

// TestUpdateSession_PersistsSessionID 更新 session 应把 JSESSIONID 写回凭证仓库。
func TestUpdateSession_PersistsSessionID(t *testing.T) {
	cred := newStubSysCredRepo()
	svc := newDirectService(&stubJwxtGateway{}, newStubExtUserRepo(), cred, &stubJwxtCache{})

	err := svc.updateSession(context.Background(), "u1", "new-session", map[string]string{"SERVERID": "x"})
	require.NoError(t, err)

	stored, err := cred.Get(context.Background(), "u1", extSysUserCache.JwxtSysCode)
	require.NoError(t, err)
	require.NotNil(t, stored)
	require.Contains(t, stored.Token, "new-session")
}

// TestLoginWithLog_Success JwxtLogin 成功后返回含 JSESSIONID 的凭证。
func TestLoginWithLog_Success(t *testing.T) {
	g := &stubJwxtGateway{loginCookies: map[string]string{"JSESSIONID": "s1"}}
	svc := newDirectService(g, newStubExtUserRepo(), newStubSysCredRepo(), &stubJwxtCache{})

	cred, err := svc.loginWithLog(context.Background(), "u1", "20260001", "pass")
	require.NoError(t, err)
	require.Equal(t, "s1", cred.Cookies["JSESSIONID"])
	require.Equal(t, int64(1), g.loginCalls.Load())
}

// TestLoginWithLog_NoSession 登录成功但未返回 JSESSIONID 时报内部错误。
func TestLoginWithLog_NoSession(t *testing.T) {
	g := &stubJwxtGateway{loginCookies: map[string]string{"SERVERID": "x"}}
	svc := newDirectService(g, newStubExtUserRepo(), newStubSysCredRepo(), &stubJwxtCache{})

	_, err := svc.loginWithLog(context.Background(), "u1", "20260001", "pass")
	require.Error(t, err)
}

// TestLoginWithLog_UpstreamError 登录失败透传错误。
func TestLoginWithLog_UpstreamError(t *testing.T) {
	g := &stubJwxtGateway{loginErr: errors.New("upstream down")}
	svc := newDirectService(g, newStubExtUserRepo(), newStubSysCredRepo(), &stubJwxtCache{})

	_, err := svc.loginWithLog(context.Background(), "u1", "20260001", "pass")
	require.EqualError(t, err, "upstream down")
}

// TestEnsureSession_LoginThenCache 首次无缓存时登录并回写，二次命中缓存。
func TestEnsureSession_LoginThenCache(t *testing.T) {
	g := &stubJwxtGateway{loginCookies: map[string]string{"JSESSIONID": "s1"}}
	cred := newStubSysCredRepo()
	svc := newDirectService(g, newStubExtUserRepo(), cred, &stubJwxtCache{})

	sid, cookies, err := svc.ensureSession(testCtx(jwxtCreds("20260001", "pass")), testJwxtBinding(), false)
	require.NoError(t, err)
	require.Equal(t, "s1", sid)
	require.Equal(t, "s1", cookies["JSESSIONID"])

	// 二次调用命中缓存，不再登录
	_, _, err = svc.ensureSession(testCtx(jwxtCreds("20260001", "pass")), testJwxtBinding(), false)
	require.NoError(t, err)
	require.Equal(t, int64(1), g.loginCalls.Load())
}

// TestEnsureSession_ForceRelogin force 强制重登。
func TestEnsureSession_ForceRelogin(t *testing.T) {
	g := &stubJwxtGateway{loginCookies: map[string]string{"JSESSIONID": "s2"}}
	cred := newStubSysCredRepo()
	svc := newDirectService(g, newStubExtUserRepo(), cred, &stubJwxtCache{})

	// 预置脏缓存
	_ = cred.Set(context.Background(), "u1", extSysUserCache.JwxtSysCode, `{"JSESSIONID":"old"}`)

	sid, _, err := svc.ensureSession(testCtx(jwxtCreds("20260001", "pass")), testJwxtBinding(), true)
	require.NoError(t, err)
	require.Equal(t, "s2", sid)
	require.Equal(t, int64(1), g.loginCalls.Load())
}

// TestEnsureSession_DirtyCacheRelogin 缓存中 JSESSIONID 为空（历史脏数据）时强制重登一次。
func TestEnsureSession_DirtyCacheRelogin(t *testing.T) {
	g := &stubJwxtGateway{loginCookies: map[string]string{"JSESSIONID": "fresh"}}
	cred := newStubSysCredRepo()
	svc := newDirectService(g, newStubExtUserRepo(), cred, &stubJwxtCache{})

	// 预置空 cookies 的脏缓存
	_ = cred.Set(context.Background(), "u1", extSysUserCache.JwxtSysCode, `{}`)

	sid, cookies, err := svc.ensureSession(testCtx(jwxtCreds("20260001", "pass")), testJwxtBinding(), false)
	require.NoError(t, err)
	require.Equal(t, "fresh", sid)
	require.Equal(t, "fresh", cookies["JSESSIONID"])
	require.Equal(t, int64(1), g.loginCalls.Load(), "脏缓存应触发一次重登")
}

// TestJwxtDirectWithRetry_Success 直连请求成功路径（不触发 session 过期重试）。
func TestJwxtDirectWithRetry_Success(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			return []byte("<html>data</html>"), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{})

	body, err := svc.JwxtRequest(testCtx(jwxtCreds("20260001", "pass")), "u1", "GET", "/kscj/cjcx_list", nil)
	require.NoError(t, err)
	require.Equal(t, "<html>data</html>", string(body))
	require.Equal(t, int64(1), g.doCalls.Load())
}

// TestJwxtDirectWithRetry_SessionExpiredRetry 首次响应为登录页（session 过期）时重登重试成功。
func TestJwxtDirectWithRetry_SessionExpiredRetry(t *testing.T) {
	var doCalls atomic.Int64
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			n := doCalls.Add(1)
			if n == 1 {
				return []byte("<title>登录</title>"), "", nil
			}
			return []byte("<html>ok</html>"), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{})

	body, err := svc.JwxtRequest(testCtx(jwxtCreds("20260001", "pass")), "u1", "GET", "/kscj/cjcx_list", nil)
	require.NoError(t, err)
	require.Equal(t, "<html>ok</html>", string(body))
	require.Equal(t, int64(2), doCalls.Load(), "应重试一次")
}

// TestJwxtDirectWithRetry_NewSessionIDWritten 响应携带新 JSESSIONID 时应写回缓存。
func TestJwxtDirectWithRetry_NewSessionIDWritten(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "old-session"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			return []byte("<html>ok</html>"), "brand-new-session", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	cred := newStubSysCredRepo()
	svc := newDirectService(g, repo, cred, &stubJwxtCache{})

	_, err := svc.JwxtRequest(testCtx(jwxtCreds("20260001", "pass")), "u1", "GET", "/kscj/cjcx_list", nil)
	require.NoError(t, err)

	stored, err := cred.Get(context.Background(), "u1", extSysUserCache.JwxtSysCode)
	require.NoError(t, err)
	require.Contains(t, stored.Token, "brand-new-session")
}

// TestJwxtDirectWithRetry_Unauthorized 持续返回登录页（session 一直过期）最终返回 UNAUTHORIZED。
func TestJwxtDirectWithRetry_SessionExhaustedUpstream(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			return []byte("<title>登录</title>"), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{})

	_, err := svc.JwxtRequest(testCtx(jwxtCreds("20260001", "pass")), "u1", "GET", "/kscj/cjcx_list", nil)
	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, apperror.ErrCodeUpstreamSessionExhausted, appErr.Code)
}

// TestJwxtDirectWithRetry_DoRequestError 上游请求报错直接返回。
func TestJwxtDirectWithRetry_DoRequestError(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			return nil, "", errors.New("upstream error")
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{})

	_, err := svc.JwxtRequest(testCtx(jwxtCreds("20260001", "pass")), "u1", "GET", "/kscj/cjcx_list", nil)
	require.EqualError(t, err, "upstream error")
}

// TestJwxtRequestViaVPNWithUser_ResolveVPNCreds 通过教务账号关联 VPN 账号完成代理请求。
func TestJwxtRequestViaVPNWithUser_ResolveVPNCreds(t *testing.T) {
	g := &stubJwxtGateway{}
	vpn := &stubVpnSessionManager{}
	repo := newStubExtUserRepo()
	enabled := true
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"), VpnEnabled: &enabled,
	})
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.VpnCasSysCode,
		Username: "20260001", Password: encryptPwd(t, "vpnpass"),
	})
	svc := NewService(g, vpn, NewJwxtAdapter(vpn), nil, credential.NewResolver(repo), newStubSysCredRepo(), &stubJwxtCache{}, false, oplog.NewRecorder())

	body, err := svc.JwxtRequest(testCtx(jwxtAndVpnCreds("20260001", "pass123", "20260001", "vpnpass")), "u1", "GET", "dzqd/cjpmzmdy.do", map[string]string{"dyz": "0"})
	require.NoError(t, err)
	require.Equal(t, "proxy-ok", string(body))
	req := vpn.lastProxyReq
	require.Equal(t, "20260001", req.VpnUser)
	require.Equal(t, "vpnpass", req.VpnPass)
	require.Contains(t, req.URL, "/jsxsd/dzqd/cjpmzmdy.do")
}

// TestJwxtRequestViaVPN_VpnNotBound forceVpn 模式但未绑定 VPN 返回 NOT_BOUND。
func TestJwxtRequestViaVPN_VpnNotBound(t *testing.T) {
	g := &stubJwxtGateway{}
	vpn := &stubVpnSessionManager{}
	repo := newStubExtUserRepo()
	svc := NewService(g, vpn, nil, nil, credential.NewResolver(repo), newStubSysCredRepo(), &stubJwxtCache{}, true, oplog.NewRecorder())

	// 不注入 vpncas 凭证 → VPN 未绑定
	_, err := svc.JwxtRequest(testCtx(jwxtCreds("20260001", "pass")), "u1", "GET", "xskb/xskb_list.do", nil)
	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, apperror.ErrCodeNotBound, appErr.Code)
}

// TestJwxtRequestViaVPN_ProxyError VPN 代理上游错误透传。
func TestJwxtRequestViaVPN_ProxyError(t *testing.T) {
	g := &stubJwxtGateway{}
	vpn := &stubVpnSessionManager{proxyFunc: func(vpncasApp.VpnProxyRequest) ([]byte, error) {
		return nil, errors.New("vpn upstream error")
	}}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.VpnCasSysCode,
		Username: "vpn1", Password: encryptPwd(t, "vpnpass"),
	})
	svc := NewService(g, vpn, NewJwxtAdapter(vpn), nil, credential.NewResolver(repo), newStubSysCredRepo(), &stubJwxtCache{}, true, oplog.NewRecorder())

	_, err := svc.JwxtRequest(testCtx(jwxtAndVpnCreds("20260001", "pass", "20260001", "vpnpass")), "u1", "GET", "xskb/xskb_list.do", nil)
	require.EqualError(t, err, "vpn upstream error")
}

// TestJwxtRequestViaVPN_FormFallbackPrefersJwxtCreds forceVpn 表单回退凭据回归：
// 用户绑定的教务账密在绑定时经 jsxsd 验证，回退登录必须优先用它，而不是只对上智慧校园
// 生效的 VPN 账密（后者会让 jsxsd 拒绝登录 → 400 LOGIN_FAILED）。
func TestJwxtRequestViaVPN_FormFallbackPrefersJwxtCreds(t *testing.T) {
	vpn := &stubVpnSessionManager{proxyFunc: func(req vpncasApp.VpnProxyRequest) ([]byte, error) {
		// 模拟 VPN 内核：业务 session 过期时回调调用方提供的重登函数
		if _, err := req.ReLogin(testCtx(jwxtCreds("20260001", "pass"))); err != nil {
			return nil, err
		}
		return []byte("<html>xskb</html>"), nil
	}}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.VpnCasSysCode,
		Username: "20260001", Password: encryptPwd(t, "vpnpass"),
	})
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "jwxtpass"),
	})
	svc := NewService(&stubJwxtGateway{}, vpn, NewJwxtAdapter(vpn), nil,
		credential.NewResolver(repo), newStubSysCredRepo(), &stubJwxtCache{}, true, oplog.NewRecorder())

	body, err := svc.JwxtRequest(testCtx(jwxtAndVpnCreds("20260001", "jwxtpass", "20260001", "vpnpass")), "u1", "GET", "xskb/xskb_list.do", nil)
	require.NoError(t, err)
	require.Equal(t, "<html>xskb</html>", string(body))
	require.Equal(t, client.BuildEncoded("20260001", "jwxtpass"), vpn.lastRawForm["encoded"])
}

// TestJwxtRequestViaVPN_FormFallbackUsesVpnCredsWhenJwxtUnbound 纯智慧校园绑定（未绑教务）时，
// 表单回退仍使用智慧校园账密。
func TestJwxtRequestViaVPN_FormFallbackUsesVpnCredsWhenJwxtUnbound(t *testing.T) {
	vpn := &stubVpnSessionManager{proxyFunc: func(req vpncasApp.VpnProxyRequest) ([]byte, error) {
		if _, err := req.ReLogin(testCtx(jwxtCreds("20260001", "pass"))); err != nil {
			return nil, err
		}
		return []byte("<html>xskb</html>"), nil
	}}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.VpnCasSysCode,
		Username: "20260001", Password: encryptPwd(t, "vpnpass"),
	})
	svc := NewService(&stubJwxtGateway{}, vpn, NewJwxtAdapter(vpn), nil,
		credential.NewResolver(repo), newStubSysCredRepo(), &stubJwxtCache{}, true, oplog.NewRecorder())

	// 不注入 jwxt 凭证 → 纯智慧校园绑定，表单回退用 vpncas 账密
	body, err := svc.JwxtRequest(testCtx(vpnCreds("20260001", "vpnpass")), "u1", "GET", "xskb/xskb_list.do", nil)
	require.NoError(t, err)
	require.Equal(t, "<html>xskb</html>", string(body))
	require.Equal(t, client.BuildEncoded("20260001", "vpnpass"), vpn.lastRawForm["encoded"])
}

// TestBoundSystemIntegration 会话凭证入口 Save/Ensure 往返（覆盖 updateSession 落库与缓存命中）。
func TestBoundSystemIntegration(t *testing.T) {
	g := &stubJwxtGateway{loginCookies: map[string]string{"JSESSIONID": "s1"}}
	cred := newStubSysCredRepo()
	svc := newDirectService(g, newStubExtUserRepo(), cred, &stubJwxtCache{})
	binding := testJwxtBinding()

	c1, err := svc.sys.EnsureResolved(testCtx(jwxtCreds("20260001", "pass")), binding, false)
	require.NoError(t, err)
	require.Equal(t, "s1", c1.Cookies["JSESSIONID"])

	c2, err := svc.sys.EnsureResolved(testCtx(jwxtCreds("20260001", "pass")), binding, false)
	require.NoError(t, err)
	require.Equal(t, "s1", c2.Cookies["JSESSIONID"])
	require.Equal(t, int64(1), g.loginCalls.Load())
}
