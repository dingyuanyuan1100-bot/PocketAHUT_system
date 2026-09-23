package interfaces

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/network/application"
	networkDomain "github.com/domye/campus/internal/network/domain"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/dbutil"
	"github.com/domye/campus/pkg/jwt"
	"github.com/domye/campus/pkg/response"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const testJWTSecret = "test-jwt-secret"

// TestMain 初始化 gin 与 config：Auth/APIRateLimit 中间件与子系统密码解密依赖 config。
func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	config.SetForTesting(config.Config{
		Auth:     config.AuthConfig{JWTSecret: testJWTSecret},
		Database: config.DatabaseConfig{SysPasswordEncryptKey: "test-network-key"},
	})
	os.Exit(m.Run())
}

// ---------- 依赖替身 ----------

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

// stubSysCredRepo 凭证仓库替身，校园网 Service 不消费凭证缓存。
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

// ---------- 构造辅助 ----------

// encryptPwd 用真实加密实现生成密文，保证 resolveVpnCreds 走真实解密路径。
func encryptPwd(t *testing.T, plain string) string {
	t.Helper()
	enc, err := credential.EncryptSysPassword(plain)
	require.NoError(t, err)
	return enc
}

// boundUser 构造已绑定校园网的用户（含加密密码）。
func boundUser(t *testing.T) *extSysUserDB.SysUser {
	t.Helper()
	return &extSysUserDB.SysUser{Username: "stu", Password: encryptPwd(t, "secret")}
}

// newHandler 构造注入替身的 Handler。
func newHandler(user *extSysUserDB.SysUser, userErr error, drcom func(method, path string, q url.Values) ([]byte, error)) *Handler {
	return NewHandler(application.NewService(&stubVpnSessMgr{drcomFunc: drcom}, credential.NewResolver(&stubExtUserRepo{user: user, err: userErr}), &stubSysCredRepo{}))
}

// newGinContext 构造直接调用 handler 的 gin 上下文（注入 userID）。
func newGinContext(t *testing.T, target, userID string) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, target, nil)
	if userID != "" {
		c.Set(middleware.ContextKeyUserID, userID)
	}
	return c, rec
}

var networkTestCreds = credential.SystemCredsMap{"vpncas": {Account: "vpn_u", Password: "vpn_p"}}

func newGinContextWithCreds(t *testing.T, target, userID string) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	c, rec := newGinContext(t, target, userID)
	ctx := credential.WithSystemCredsMap(c.Request.Context(), networkTestCreds)
	c.Request = c.Request.WithContext(ctx)
	return c, rec
}

// newGinContextPost 构造 POST 请求的 gin 上下文（注入 userID + JSON body）。
func newGinContextPost(t *testing.T, target, userID string, body string) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	c.Request = req
	if userID != "" {
		c.Set(middleware.ContextKeyUserID, userID)
	}
	return c, rec
}

func newGinContextPostWithCreds(t *testing.T, target, userID string, body string) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	c, rec := newGinContextPost(t, target, userID, body)
	ctx := credential.WithSystemCredsMap(c.Request.Context(), networkTestCreds)
	c.Request = c.Request.WithContext(ctx)
	return c, rec
}

// decodeResponse 解析统一响应结构。
func decodeResponse(t *testing.T, rec *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var resp response.Response
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	return resp
}

// dataAs 将响应 data 反序列化为指定类型。
func dataAs[T any](t *testing.T, resp response.Response) T {
	t.Helper()
	raw, err := json.Marshal(resp.Data)
	require.NoError(t, err)
	var v T
	require.NoError(t, json.Unmarshal(raw, &v))
	return v
}

// ---------- GetAccountStatus ----------

func TestGetAccountStatus_Success(t *testing.T) {
	c, rec := newGinContextWithCreds(t, "/network/account", "u1")
	newHandler(boundUser(t), nil, func(method, path string, q url.Values) ([]byte, error) {
		require.Equal(t, "/Self/dashboard", path)
		return []byte(`<html><body><dl><dd>已用时长</dd><dt>13 <small class="unit">分钟</small></dt></dl><dl><dd>已用流量</dd><dt>22 <small class="unit">M</small></dt></dl></body></html>`), nil
	}).GetAccountStatus(c)

	require.Equal(t, http.StatusOK, rec.Code)
	resp := decodeResponse(t, rec)
	require.Equal(t, 200, resp.Code)
	status := dataAs[networkDomain.AccountStatus](t, resp)
	require.Equal(t, "22", status.UsedTraffic)
}

func TestGetAccountStatus_NotBound(t *testing.T) {
	c, rec := newGinContext(t, "/network/account", "u1")
	newHandler(nil, dbutil.ErrNotFound, nil).GetAccountStatus(c)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	resp := decodeResponse(t, rec)
	require.Equal(t, "NOT_BOUND", resp.ErrorCode)
}

func TestGetAccountStatus_UpstreamError(t *testing.T) {
	c, rec := newGinContextWithCreds(t, "/network/account", "u1")
	newHandler(boundUser(t), nil, func(method, path string, q url.Values) ([]byte, error) {
		return nil, errors.New("upstream down")
	}).GetAccountStatus(c)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	resp := decodeResponse(t, rec)
	require.Equal(t, "UPSTREAM_ERROR", resp.ErrorCode)
}

// ---------- GetLoginHistory ----------

func TestGetLoginHistory_Success(t *testing.T) {
	c, rec := newGinContextWithCreds(t, "/network/login-history", "u1")
	newHandler(boundUser(t), nil, func(method, path string, q url.Values) ([]byte, error) {
		require.Equal(t, "/Self/dashboard/getLoginHistory", path)
		return []byte(`[[1700000000000,1700003600000,"10.0.0.1","AA:BB:CC:DD:EE:FF",60,1024.5,"包月",0.5,null,"#PC","PC",1]]`), nil
	}).GetLoginHistory(c)

	require.Equal(t, http.StatusOK, rec.Code)
	resp := decodeResponse(t, rec)
	require.Equal(t, 200, resp.Code)
	items := dataAs[[]networkDomain.LoginHistoryItem](t, resp)
	require.Len(t, items, 1)
	require.Equal(t, "10.0.0.1", items[0].IP)
}

func TestGetLoginHistory_NotBound(t *testing.T) {
	c, rec := newGinContext(t, "/network/login-history", "u1")
	newHandler(nil, dbutil.ErrNotFound, nil).GetLoginHistory(c)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Equal(t, "NOT_BOUND", decodeResponse(t, rec).ErrorCode)
}

func TestGetLoginHistory_UpstreamError(t *testing.T) {
	c, rec := newGinContextWithCreds(t, "/network/login-history", "u1")
	newHandler(boundUser(t), nil, func(method, path string, q url.Values) ([]byte, error) {
		return nil, errors.New("upstream down")
	}).GetLoginHistory(c)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.Equal(t, "UPSTREAM_ERROR", decodeResponse(t, rec).ErrorCode)
}

// ---------- GetOnlineDevices ----------

func TestGetOnlineDevices_Success(t *testing.T) {
	c, rec := newGinContextWithCreds(t, "/network/online", "u1")
	newHandler(boundUser(t), nil, func(method, path string, q url.Values) ([]byte, error) {
		require.Equal(t, "/Self/dashboard/getOnlineList", path)
		return []byte(`[{"brasid":"2","downFlow":"1000","hostName":"PC-01","ip":"10.0.0.2","loginTime":"2026-08-03 10:00:00","mac":"112233445566","sessionId":"1","terminalType":"#PC","upFlow":"500","useTime":"7200","userId":1}]`), nil
	}).GetOnlineDevices(c)

	require.Equal(t, http.StatusOK, rec.Code)
	resp := decodeResponse(t, rec)
	require.Equal(t, 200, resp.Code)
	devices := dataAs[[]networkDomain.OnlineDevice](t, resp)
	require.Len(t, devices, 1)
	require.Equal(t, "10.0.0.2", devices[0].IP)
}

func TestGetOnlineDevices_UpstreamError(t *testing.T) {
	c, rec := newGinContextWithCreds(t, "/network/online", "u1")
	newHandler(boundUser(t), nil, func(method, path string, q url.Values) ([]byte, error) {
		return nil, errors.New("upstream down")
	}).GetOnlineDevices(c)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.Equal(t, "UPSTREAM_ERROR", decodeResponse(t, rec).ErrorCode)
}

// ---------- ForceOffline ----------

func TestForceOffline_Success(t *testing.T) {
	c, rec := newGinContextPostWithCreds(t, "/network/offline", "u1", `{"session_id":"123"}`)
	newHandler(boundUser(t), nil, func(method, path string, q url.Values) ([]byte, error) {
		require.Equal(t, "/Self/dashboard/tooffline", path)
		require.Equal(t, "123", q.Get("sessionid"))
		return []byte(`{"success":true}`), nil
	}).ForceOffline(c)

	require.Equal(t, http.StatusOK, rec.Code)
	resp := decodeResponse(t, rec)
	require.Equal(t, 200, resp.Code)
}

func TestForceOffline_MissingSessionID(t *testing.T) {
	c, rec := newGinContextPostWithCreds(t, "/network/offline", "u1", `{}`)
	newHandler(boundUser(t), nil, nil).ForceOffline(c)

	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestForceOffline_MalformedOutcomeReturnsEffectUnknown(t *testing.T) {
	c, rec := newGinContextPostWithCreds(t, "/network/offline", "u1", `{"session_id":"123"}`)
	newHandler(boundUser(t), nil, func(method, path string, q url.Values) ([]byte, error) {
		return []byte(`<html>ambiguous result</html>`), nil
	}).ForceOffline(c)

	require.Equal(t, http.StatusBadGateway, rec.Code)
	resp := decodeResponse(t, rec)
	require.Equal(t, "UPSTREAM_EFFECT_UNKNOWN", resp.ErrorCode)
	require.Contains(t, resp.Message, "勿直接重复提交")
}

// ---------- GetBoundDevices ----------

func TestGetBoundDevices_Success(t *testing.T) {
	body := `<html><body>我的设备
		<div class="card">
			<span class="label">MAC 地址</span><span class="value">AA:BB:CC:DD:EE:FF</span>
			<span class="label">终端信息</span><span class="value">Windows 11</span>
			<span class="label">最近登录时间</span><span class="value">2026-08-03 10:30</span>
			<span class="label">最近登录 IP</span><span class="value">10.0.0.9</span>
		</div>
	</body></html>`
	c, rec := newGinContextWithCreds(t, "/network/devices", "u1")
	newHandler(boundUser(t), nil, func(method, path string, q url.Values) ([]byte, error) {
		require.Equal(t, "/Self/service/myMac", path)
		return []byte(body), nil
	}).GetBoundDevices(c)

	require.Equal(t, http.StatusOK, rec.Code)
	resp := decodeResponse(t, rec)
	require.Equal(t, 200, resp.Code)
	devices := dataAs[[]networkDomain.BoundDevice](t, resp)
	require.Len(t, devices, 1)
	require.Equal(t, "AA:BB:CC:DD:EE:FF", devices[0].MAC)
}

func TestGetBoundDevices_UpstreamError(t *testing.T) {
	c, rec := newGinContextWithCreds(t, "/network/devices", "u1")
	newHandler(boundUser(t), nil, func(method, path string, q url.Values) ([]byte, error) {
		return nil, errors.New("upstream down")
	}).GetBoundDevices(c)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.Equal(t, "UPSTREAM_ERROR", decodeResponse(t, rec).ErrorCode)
}

// ---------- Ping ----------
// ---------- 路由注册与可达性 ----------

func TestRegisterRoutes_NetworkRoutesRegistered(t *testing.T) {
	r := gin.New()
	RegisterRoutes(NewHandler(nil))(r)

	var got []string
	for _, rt := range r.Routes() {
		got = append(got, rt.Method+" "+rt.Path)
	}
	require.Contains(t, got, "GET /network/account")
	require.Contains(t, got, "GET /network/login-history")
	require.Contains(t, got, "GET /network/online")
	require.Contains(t, got, "GET /network/devices")
}

// authToken 生成测试 JWT（与 TestMain 注入的密钥一致）。
func authToken(t *testing.T) string {
	t.Helper()
	token, err := jwt.GenerateToken("u1", "u1", testJWTSecret)
	require.NoError(t, err)
	return token
}

// doRequest 向 engine 发请求并返回响应记录器。
func doRequest(t *testing.T, engine *gin.Engine, method, target, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	// 注入子系统凭证到请求头
	credsJSON, _ := json.Marshal(networkTestCreds)
	req.Header.Set("X-System-Creds", base64.StdEncoding.EncodeToString(credsJSON))
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

// TestNetworkRoutes_EndToEnd 走完整路由链验证可达性与认证中间件。
func TestNetworkRoutes_EndToEnd(t *testing.T) {
	engine := gin.New()
	engine.Use(middleware.SystemCredsMiddleware())
	RegisterRoutes(newHandler(boundUser(t), nil, func(method, path string, q url.Values) ([]byte, error) {
		return []byte(`<html><body><dl><dd>已用时长</dd><dt>13 <small class="unit">分钟</small></dt></dl><dl><dd>已用流量</dd><dt>22 <small class="unit">M</small></dt></dl></body></html>`), nil
	}))(engine)

	// 未认证 → 401；认证后 → 200。
	rec := doRequest(t, engine, http.MethodGet, "/network/account", "")
	require.Equal(t, http.StatusUnauthorized, rec.Code)
	rec = doRequest(t, engine, http.MethodGet, "/network/account", authToken(t))
	require.Equal(t, http.StatusOK, rec.Code)
}

// TestNetworkRoutes_InvalidToken 非法 token 返回 401。
func TestNetworkRoutes_InvalidToken(t *testing.T) {
	engine := gin.New()
	RegisterRoutes(newHandler(boundUser(t), nil, nil))(engine)

	rec := doRequest(t, engine, http.MethodGet, "/network/account", "bad-token")
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}
