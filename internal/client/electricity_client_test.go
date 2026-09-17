package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/credential"
	elecDomain "github.com/domye/campus/internal/electricity/domain"
	"github.com/domye/campus/internal/vpncas/cas"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/dbutil"
	"github.com/domye/campus/pkg/operationoutcome"
	"github.com/domye/campus/pkg/session"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMain 注入测试配置：解密智慧校园绑定密码依赖 config.GetConfig()，未初始化会 os.Exit(1)。
func TestMain(m *testing.M) {
	config.SetForTesting(config.Config{
		Database: config.DatabaseConfig{SysPasswordEncryptKey: "test-electricity-key"},
	})
	m.Run()
}

const (
	testUserID  = 42
	testIDToken = "header.payload.signature"
)

// ---------- 测试替身 ----------

// memTokenRepo 内存 token 仓储替身，模拟 sys_cred:<userID> 槽位。
type memTokenRepo struct {
	mu     sync.Mutex
	tokens map[string]string
}

func newMemTokenRepo() *memTokenRepo {
	return &memTokenRepo{tokens: map[string]string{}}
}

func (m *memTokenRepo) Get(_ context.Context, key, sysCode string) (string, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	token, ok := m.tokens[sysCode+":"+key]
	return token, ok, nil
}

func (m *memTokenRepo) Set(_ context.Context, key, sysCode, token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tokens[sysCode+":"+key] = token
	return nil
}

var _ session.TokenCredentialRepo = (*memTokenRepo)(nil)

// stubExtUserRepo 绑定仓储替身：只认已 add 的 (userID, sysCode) 行。
type stubExtUserRepo struct {
	mu   sync.Mutex
	rows map[string]*extSysUserDB.SysUser
}

func newStubExtUserRepo() *stubExtUserRepo {
	return &stubExtUserRepo{rows: map[string]*extSysUserDB.SysUser{}}
}

func (r *stubExtUserRepo) add(u *extSysUserDB.SysUser) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows[u.UserID+"|"+u.SysCode] = u
}

func (r *stubExtUserRepo) GetSysUserByUserID(_ context.Context, userID, sysCode string) (*extSysUserDB.SysUser, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if u, ok := r.rows[userID+"|"+sysCode]; ok {
		return u, nil
	}
	return nil, dbutil.ErrNotFound
}

func (r *stubExtUserRepo) GetSysUserByUsername(_ context.Context, _, _ string) (*extSysUserDB.SysUser, error) {
	return nil, dbutil.ErrNotFound
}

func (r *stubExtUserRepo) UpsertSysUser(context.Context, string, string, string, string) error {
	return nil
}
func (r *stubExtUserRepo) DeleteSysUser(context.Context, string, string) error { return nil }
func (r *stubExtUserRepo) ListSysUsersByUserID(context.Context, string) ([]extSysUserDB.SysUser, error) {
	return nil, nil
}
func (r *stubExtUserRepo) UpdateVpnEnabled(context.Context, string, string, *bool) error { return nil }

var _ extSysUserDB.ExtUserRepoInterface = (*stubExtUserRepo)(nil)

// vpnBoundRepo 含 testUserID 智慧校园绑定的仓储（电费凭证的授权来源）。
func vpnBoundRepo(t *testing.T) *stubExtUserRepo {
	t.Helper()
	enc, err := credential.EncryptSysPassword("secret")
	require.NoError(t, err)
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID:   strconv.Itoa(testUserID),
		SysCode:  extSysUserCache.VpnCasSysCode,
		Username: "20260001",
		Password: enc,
	})
	return repo
}

// stubCASLoginer CAS 登录替身：记录调用参数，返回预置 idToken。
type stubCASLoginer struct {
	token  string
	err    error
	calls  atomic.Int64
	lastSe atomic.Value
}

func (s *stubCASLoginer) LoginByCAS(_ context.Context, _, _, serviceURL string) (string, error) {
	s.calls.Add(1)
	s.lastSe.Store(serviceURL)
	if s.err != nil {
		return "", s.err
	}
	return s.token, nil
}

var _ cas.CASLoginer = (*stubCASLoginer)(nil)

// newElectricityClient 用真实构造函数装配指向测试 server 的客户端。
func newElectricityClient(t *testing.T, srv *httptest.Server, tokens session.TokenCredentialRepo, repo *stubExtUserRepo, casLoginer cas.CASLoginer) *ElectricityClient {
	t.Helper()
	c := NewElectricityClient(ElectricityOptions{
		BaseURL:  srv.URL,
		Resolver: credential.NewResolver(repo),
		Tokens:   tokens,
		CAS:      casLoginer,
	})
	return &c
}

// newDefaultClient 用默认替身（已绑定智慧校园账号）构造客户端。
func newDefaultClient(t *testing.T, srv *httptest.Server, tokens session.TokenCredentialRepo) (*ElectricityClient, *stubCASLoginer) {
	t.Helper()
	casLoginer := &stubCASLoginer{token: testIDToken}
	return newElectricityClient(t, srv, tokens, vpnBoundRepo(t), casLoginer), casLoginer
}

// presaveElectricityCreds 预置有效凭证，跳过首登。
func presaveElectricityCreds(t *testing.T, tokens session.TokenCredentialRepo) {
	t.Helper()
	require.NoError(t, tokens.Set(context.Background(), strconv.Itoa(testUserID),
		extSysUserCache.ElectricitySysCode, `{"SID":"sess-1"}`))
}

// ssoLoginHandler 模拟电费系统 CAS 免密入口：校验 idToken 参数并下发会话 cookie。
func ssoLoginHandler(t *testing.T, hits *atomic.Int64) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, ElectricitySSOPath, r.URL.Path)
		assert.Equal(t, testIDToken, r.URL.Query().Get(ElectricityIDTokenParam))
		assert.Equal(t, ElectricitySSORedirect, r.URL.Query().Get("redirectUrl"))
		hits.Add(1)
		http.SetCookie(w, &http.Cookie{Name: ElectricitySessionCookie, Value: "sess-fresh", Path: "/"})
		http.SetCookie(w, &http.Cookie{Name: "EF.WAP.Auth", Value: "wap-fresh", Path: "/"})
		w.Header().Set("Location", ElectricitySSORedirect)
		w.WriteHeader(http.StatusFound)
	}
}

// ---------- 免密登录 ----------

// TestElectricitySSOLoginUsesVpnCasAccount 免密登录使用用户绑定的智慧校园账号换取 idToken，
// 并以 X-Id-Token 参数请求电费 /sso/cas/ 获取会话 cookie。
func TestElectricitySSOLoginUsesVpnCasAccount(t *testing.T) {
	var ssoHits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == ElectricitySSOPath {
			ssoLoginHandler(t, &ssoHits)(w, r)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)

	tokens := newMemTokenRepo()
	c, casLoginer := newDefaultClient(t, srv, tokens)

	cookies, err := c.ensureLogin(context.Background(), strconv.Itoa(testUserID))

	require.NoError(t, err)
	assert.Equal(t, "sess-fresh", cookies[ElectricitySessionCookie])
	assert.Equal(t, "wap-fresh", cookies["EF.WAP.Auth"])
	assert.Equal(t, int64(1), casLoginer.calls.Load(), "应通过 CAS 换取 idToken")
	assert.Equal(t, int64(1), ssoHits.Load())
}

// TestElectricityEnsureLoginRejectsUnboundUserWithCachedCookie 解绑后即使有缓存 cookie 也不得复用。
func TestElectricityEnsureLoginRejectsUnboundUserWithCachedCookie(t *testing.T) {
	var ssoHits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(ssoLoginHandler(t, &ssoHits)))
	t.Cleanup(srv.Close)

	tokens := newMemTokenRepo()
	presaveElectricityCreds(t, tokens)
	casLoginer := &stubCASLoginer{token: testIDToken}
	// 智慧校园绑定已被解绑：仓储里没有 vpncas 行
	c := newElectricityClient(t, srv, tokens, newStubExtUserRepo(), casLoginer)

	_, err := c.ensureLogin(context.Background(), strconv.Itoa(testUserID))

	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperror.ErrCodeNotBound, appErr.Code)
	assert.Zero(t, ssoHits.Load(), "绑定失效时不应回退到重新登录")
	assert.Zero(t, casLoginer.calls.Load(), "绑定失效时不应发起 CAS 登录")
}

// TestElectricitySSOLoginWithoutSessionCookieFails 上游未下发会话 cookie 时视为登录失败。
func TestElectricitySSOLoginWithoutSessionCookieFails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusFound)
	}))
	t.Cleanup(srv.Close)

	c, _ := newDefaultClient(t, srv, newMemTokenRepo())

	_, err := c.ensureLogin(context.Background(), strconv.Itoa(testUserID))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "未获得会话 cookie")
}

// TestElectricitySSOLoginWithoutBindingFails 未绑定智慧校园账号时上抛绑定错误，不发起 CAS 登录。
func TestElectricitySSOLoginWithoutBindingFails(t *testing.T) {
	var ssoHits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(ssoLoginHandler(t, &ssoHits)))
	t.Cleanup(srv.Close)

	casLoginer := &stubCASLoginer{token: testIDToken}
	c := newElectricityClient(t, srv, newMemTokenRepo(), newStubExtUserRepo(), casLoginer)

	_, err := c.ensureLogin(context.Background(), strconv.Itoa(testUserID))

	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperror.ErrCodeNotBound, appErr.Code)
	assert.Zero(t, ssoHits.Load(), "未绑定时不应对上游发起免密请求")
	assert.Equal(t, int64(0), casLoginer.calls.Load())
}

// TestElectricityRequestAutoLoginAndReloginOnUnauthorized 首次自动免密登录，检测到未授权后强制重登并重试。
func TestElectricityRequestAutoLoginAndReloginOnUnauthorized(t *testing.T) {
	var ssoHits atomic.Int64
	var roomHits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case ElectricitySSOPath:
			ssoLoginHandler(t, &ssoHits)(w, r)
		case "/Charge/GetIMS_AHUTService":
			roomHits.Add(1)
			w.Header().Set("Content-Type", "application/json")
			if roomHits.Load() == 1 {
				_, _ = w.Write([]byte(`{"Code":10001,"Msg":"未登录"}`))
				return
			}
			_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok","Data":{"room_id":"301"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	c, _ := newDefaultClient(t, srv, newMemTokenRepo())

	var result elecDomain.ElectricityRoomInfoResponse
	err := c.ElectricityRequest(context.Background(), testUserID, "POST", "/Charge/GetIMS_AHUTService", map[string]string{"xiaoqu": "东区"}, &result)

	require.NoError(t, err)
	assert.Equal(t, 0, result.Code)
	assert.Equal(t, int64(2), ssoHits.Load(), "首登 + 未授权重登应各一次")
	assert.Equal(t, int64(2), roomHits.Load())
}

// TestElectricityRequestLoginFailure 首登失败时上抛错误（不做默认兜底）。
func TestElectricityRequestLoginFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Code":10001,"Msg":"登录失败"}`))
	}))
	t.Cleanup(srv.Close)
	c, _ := newDefaultClient(t, srv, newMemTokenRepo())

	var result elecDomain.ElectricityRoomInfoResponse
	err := c.ElectricityRequest(context.Background(), testUserID, "POST", "/x", nil, &result)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "未获得会话 cookie")
}

// ---------- 业务请求 ----------

// TestElectricityGetRoomChargeInfo 命中缓存凭证直接查询房间信息。
func TestElectricityGetRoomChargeInfo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/Charge/GetIMS_AHUTService", r.URL.Path)
		cookie, err := r.Cookie("SID")
		require.NoError(t, err)
		require.Equal(t, "sess-1", cookie.Value)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok","Data":{"room_id":"301","RemainAmp":12.5}}`))
	}))
	t.Cleanup(srv.Close)
	tokens := newMemTokenRepo()
	presaveElectricityCreds(t, tokens)
	c, _ := newDefaultClient(t, srv, tokens)

	info, err := c.GetRoomChargeInfo(context.Background(), testUserID, "东区", "1", "301", "room")

	require.NoError(t, err)
	require.NotNil(t, info)
	assert.Equal(t, "301", info.RoomID)
	assert.Equal(t, 12.5, info.RemainAmp)
}

// TestElectricityGetRoomChargeInfoNoData 房间接口未返回数据时报错。
func TestElectricityGetRoomChargeInfoNoData(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok","Data":null}`))
	}))
	t.Cleanup(srv.Close)
	tokens := newMemTokenRepo()
	presaveElectricityCreds(t, tokens)
	c, _ := newDefaultClient(t, srv, tokens)

	_, err := c.GetRoomChargeInfo(context.Background(), testUserID, "东区", "1", "301", "room")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "未返回数据")
}

// TestElectricityCreateIMSOrder 创建订单返回平台订单号。
func TestElectricityCreateIMSOrder(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/Charge/CreateIMSOrder", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok","Data":{"OrderNo":"ORD-1"}}`))
	}))
	t.Cleanup(srv.Close)
	tokens := newMemTokenRepo()
	presaveElectricityCreds(t, tokens)
	c, _ := newDefaultClient(t, srv, tokens)

	orderNo, err := c.CreateIMSOrder(context.Background(), testUserID, 50.5, "东区", "301")

	require.NoError(t, err)
	assert.Equal(t, "ORD-1", orderNo)
}

// TestElectricityCreateIMSOrderEmptyOrderNo 未返回订单号时报错。
func TestElectricityCreateIMSOrderEmptyOrderNo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok","Data":{"OrderNo":""}}`))
	}))
	t.Cleanup(srv.Close)
	tokens := newMemTokenRepo()
	presaveElectricityCreds(t, tokens)
	c, _ := newDefaultClient(t, srv, tokens)

	_, err := c.CreateIMSOrder(context.Background(), testUserID, 10, "东区", "301")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "缺少订单号")
	assert.True(t, operationoutcome.IsEffectUnknown(err), "上游声称成功但丢失订单号时无法证明是否已建单")
}

func TestElectricityCreateIMSOrderDispatchFailureIsEffectUnknown(t *testing.T) {
	var orderHits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Charge/CreateIMSOrder" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		orderHits.Add(1)
		hijacker, ok := w.(http.Hijacker)
		require.True(t, ok)
		conn, _, err := hijacker.Hijack()
		require.NoError(t, err)
		_ = conn.Close()
	}))
	t.Cleanup(srv.Close)
	tokens := newMemTokenRepo()
	presaveElectricityCreds(t, tokens)
	c, _ := newDefaultClient(t, srv, tokens)

	_, err := c.CreateIMSOrder(context.Background(), testUserID, 10, "东区", "301")

	require.Error(t, err)
	assert.True(t, operationoutcome.IsEffectUnknown(err))
	assert.Equal(t, int64(1), orderHits.Load(), "mutation must not be replayed")
}

func TestElectricityCreateIMSOrderLoginFailureIsNotEffectUnknown(t *testing.T) {
	var orderHits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case ElectricitySSOPath:
			w.WriteHeader(http.StatusFound)
		case "/Charge/CreateIMSOrder":
			orderHits.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	t.Cleanup(srv.Close)
	c, _ := newDefaultClient(t, srv, newMemTokenRepo())

	_, err := c.CreateIMSOrder(context.Background(), testUserID, 10, "东区", "301")

	require.Error(t, err)
	assert.False(t, operationoutcome.IsEffectUnknown(err), "login rejection occurs before order dispatch")
	assert.Zero(t, orderHits.Load())
}

// TestElectricityGetChargeOrderStatus 查询订单状态返回 TradeState。
func TestElectricityGetChargeOrderStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/Pay/GetOrderStatusService", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok","Data":{"TradeState":"S"}}`))
	}))
	t.Cleanup(srv.Close)
	tokens := newMemTokenRepo()
	presaveElectricityCreds(t, tokens)
	c, _ := newDefaultClient(t, srv, tokens)

	state, err := c.GetChargeOrderStatus(context.Background(), testUserID, "ORD-1")

	require.NoError(t, err)
	assert.Equal(t, "S", state)
}

// TestElectricityGetChargeOrderDetail 查询订单支付明细。
func TestElectricityGetChargeOrderDetail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/Pay/PayHistoryDetailService", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok","Data":{"PayWayName":"微信","TranNo":"T-1","TranAmt":50.5}}`))
	}))
	t.Cleanup(srv.Close)
	tokens := newMemTokenRepo()
	presaveElectricityCreds(t, tokens)
	c, _ := newDefaultClient(t, srv, tokens)

	detail, err := c.GetChargeOrderDetail(context.Background(), testUserID, "ORD-1")

	require.NoError(t, err)
	require.NotNil(t, detail)
	assert.Equal(t, "微信", detail.PayWayName)
	assert.Equal(t, 50.5, detail.TranAmt)
}

// TestElectricityGetWeChatPayURL 从 302 中提取微信 Native 支付链接。
func TestElectricityGetWeChatPayURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/Pay/OrderPayment/", r.URL.Path)
		assert.Equal(t, "ORD-1", r.URL.Query().Get("orderNo"))
		w.Header().Set("Location", "http://example.com/WeiXinPayQR?url=weixin%3A%2F%2Fwxpay%2Fbizpayurl%3Fpr%3Dabc")
		w.WriteHeader(http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	tokens := newMemTokenRepo()
	presaveElectricityCreds(t, tokens)
	c, _ := newDefaultClient(t, srv, tokens)

	payURL, err := c.GetWeChatPayURL(context.Background(), testUserID, "ORD-1")

	require.NoError(t, err)
	assert.Equal(t, "weixin://wxpay/bizpayurl?pr=abc", payURL)
}

// TestElectricityGetWeChatPayURLReloginRetry 首次未拿到支付链接时重登后重试成功。
func TestElectricityGetWeChatPayURLReloginRetry(t *testing.T) {
	var ssoHits atomic.Int64
	var payHits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case ElectricitySSOPath:
			ssoLoginHandler(t, &ssoHits)(w, r)
		case "/Pay/OrderPayment/":
			if payHits.Add(1) == 1 {
				w.WriteHeader(http.StatusOK)
				return
			}
			w.Header().Set("Location", "http://example.com/WeiXinPayQR?url=weixin%3A%2F%2Fwxpay%2Fbizpayurl%3Fpr%3Dxyz")
			w.WriteHeader(http.StatusFound)
		}
	}))
	t.Cleanup(srv.Close)
	tokens := newMemTokenRepo()
	presaveElectricityCreds(t, tokens)
	c, _ := newDefaultClient(t, srv, tokens)

	payURL, err := c.GetWeChatPayURL(context.Background(), testUserID, "ORD-1")

	require.NoError(t, err)
	assert.Equal(t, "weixin://wxpay/bizpayurl?pr=xyz", payURL)
	assert.Equal(t, int64(1), ssoHits.Load(), "仅重登一次")
	assert.Equal(t, int64(2), payHits.Load())
}

// TestElectricityGetWeChatPayURLNoPayURL 重登后仍未拿到支付链接时报错。
func TestElectricityGetWeChatPayURLNoPayURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case ElectricitySSOPath:
			http.SetCookie(w, &http.Cookie{Name: ElectricitySessionCookie, Value: "sess-fresh", Path: "/"})
			w.Header().Set("Location", ElectricitySSORedirect)
			w.WriteHeader(http.StatusFound)
		case "/Pay/OrderPayment/":
			w.WriteHeader(http.StatusOK)
		}
	}))
	t.Cleanup(srv.Close)
	tokens := newMemTokenRepo()
	presaveElectricityCreds(t, tokens)
	c, _ := newDefaultClient(t, srv, tokens)

	_, err := c.GetWeChatPayURL(context.Background(), testUserID, "ORD-1")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "订单不存在或已超时")
}
