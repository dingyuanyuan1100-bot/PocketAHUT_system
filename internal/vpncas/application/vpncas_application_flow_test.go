package application

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/domye/campus/internal/client"
	jwxtDomain "github.com/domye/campus/internal/jwxt/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/operationoutcome"
	"github.com/domye/campus/pkg/ttlcache"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// flowGatewayStub 可编程 VPN 网关替身：按需注入登录/代理/同步/302 行为，并统计调用次数。
// 支持并发调用（计数器用互斥锁保护）。
type flowGatewayStub struct {
	mu           sync.Mutex
	loginFunc    func(ctx context.Context, account, password string) (map[string]string, error)
	proxyFunc    func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error)
	syncFunc     func(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error)
	locationFunc func(ctx context.Context, cookies map[string]string, url string) (string, error)

	loginCount   int
	proxyCount   int
	syncCount    int
	triggerCount int
}

func (g *flowGatewayStub) LoginFlow(ctx context.Context, account, password string) (map[string]string, error) {
	g.mu.Lock()
	g.loginCount++
	g.mu.Unlock()
	if g.loginFunc != nil {
		return g.loginFunc(ctx, account, password)
	}
	return nil, nil
}

func (g *flowGatewayStub) CookieSyncRequest(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error) {
	g.mu.Lock()
	g.syncCount++
	g.mu.Unlock()
	if g.syncFunc != nil {
		return g.syncFunc(ctx, cookies, host, scheme, path)
	}
	return nil, nil
}

func (g *flowGatewayStub) ProxyRequest(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
	g.mu.Lock()
	g.proxyCount++
	g.mu.Unlock()
	if g.proxyFunc != nil {
		return g.proxyFunc(ctx, method, url, cookies, form, headers)
	}
	return nil, nil
}

func (g *flowGatewayStub) TriggerSession(ctx context.Context, cookies map[string]string, host, scheme string) {
	g.mu.Lock()
	g.triggerCount++
	g.mu.Unlock()
}

func (g *flowGatewayStub) GetLocation(ctx context.Context, cookies map[string]string, url string) (string, error) {
	if g.locationFunc != nil {
		return g.locationFunc(ctx, cookies, url)
	}
	return "", nil
}

var _ client.VpnCasGateway = (*flowGatewayStub)(nil)

// memSysCredRepo 内存凭证仓库，模拟 Redis SysCredentialRepo 的 Token/UpdatedAt 语义。
// 支持并发调用（map 用互斥锁保护）。
type memSysCredRepo struct {
	mu    sync.Mutex
	store map[string]*extSysUserCache.SysCredential
}

func newMemSysCredRepo() *memSysCredRepo {
	return &memSysCredRepo{store: make(map[string]*extSysUserCache.SysCredential)}
}

func (m *memSysCredRepo) key(userID, sysCode string) string { return userID + "|" + sysCode }

func (m *memSysCredRepo) Get(ctx context.Context, userID, sysCode string) (*extSysUserCache.SysCredential, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.store[m.key(userID, sysCode)]
	if !ok {
		return nil, nil
	}
	cp := *c
	return &cp, nil
}

func (m *memSysCredRepo) All(ctx context.Context, userID string) (extSysUserCache.SysCredentials, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(extSysUserCache.SysCredentials)
	for k, v := range m.store {
		if rest, ok := strings.CutPrefix(k, userID+"|"); ok {
			out[rest] = v
		}
	}
	return out, nil
}

func (m *memSysCredRepo) Set(ctx context.Context, userID, sysCode, token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.store[m.key(userID, sysCode)]
	if !ok {
		c = &extSysUserCache.SysCredential{}
		m.store[m.key(userID, sysCode)] = c
	}
	c.Token = token
	c.UpdatedAt = time.Now().Unix()
	return nil
}

func (m *memSysCredRepo) Delete(ctx context.Context, userID, sysCode string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.store, m.key(userID, sysCode))
	return nil
}

func (m *memSysCredRepo) GetElectricityCredential(ctx context.Context) (map[string]string, error) {
	return nil, nil
}

func (m *memSysCredRepo) SetElectricityCredential(ctx context.Context, cookies map[string]string) error {
	return nil
}

// inject 直接写入凭证（测试构造历史 UpdatedAt 等场景）。
func (m *memSysCredRepo) inject(userID, sysCode string, c *extSysUserCache.SysCredential) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.store[m.key(userID, sysCode)] = c
}

var _ extSysUserCache.SysCredentialRepoInterface = (*memSysCredRepo)(nil)

// newTestService 构造直连 stub 的 Service（绕过构造函数以便注入内存仓库）。
func newTestService(stub client.VpnCasGateway, repo extSysUserCache.SysCredentialRepoInterface) (*Service, *JwxtAdapter) {
	svc := &Service{
		vpnClient:   stub,
		sysCredRepo: repo,
		syncCache:   ttlcache.New[map[string]string](0),
		syncTTL:     time.Minute,
	}
	adapter := NewJwxtAdapter(svc)
	return svc, adapter
}

// 测试固定样本
const (
	testVpnCookieKey     = "wengine_vpn_ticket_test"
	testVPNSessionCookie = `{"wengine_vpn_ticket_test":"ticket-abc"}`
)

func validVPNCookies() map[string]string {
	return map[string]string{testVpnCookieKey: "ticket-abc"}
}

// vpnLoginPageBody VPN 登录页样本（IsVpnLoginPage 判定特征）
func vpnLoginPageBody() []byte {
	return []byte(`<html><input name="execution" value="x"><input name="username"><input name="password"></html>`)
}

// jwxtLoggedInBody jwxt 已登录主框架样本（isJwxtLoggedInBody 判定特征）
func jwxtLoggedInBody() []byte {
	return []byte(`<html><title>教学一体化服务平台</title><frameset><frame src="/jsxsd/framework/xsMain.jsp"></frameset></html>`)
}

// queueSync 顺序出队的 CookieSyncRequest 响应构造器。
func queueSync(resps ...[]byte) func(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error) {
	var idx int
	return func(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error) {
		if idx >= len(resps) {
			idx = len(resps) - 1
		}
		b := resps[idx]
		idx++
		return b, nil
	}
}

func appErrCode(err error) apperror.ErrorCode {
	var ae *apperror.AppError
	if errors.As(err, &ae) {
		return ae.Code
	}
	return ""
}

// ---------- 基础方法 ----------

func TestNewService(t *testing.T) {
	stub := &flowGatewayStub{}
	svc := NewService(stub, nil, nil, newMemSysCredRepo())
	if svc.vpnClient != stub || svc.syncCache == nil {
		t.Fatal("NewService 初始化不完整")
	}
}

func TestLoginPersistsCookies(t *testing.T) {
	stub := &flowGatewayStub{loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
		return validVPNCookies(), nil
	}}
	repo := newMemSysCredRepo()
	svc, _ := newTestService(stub, repo)
	_ = NewJwxtAppAdapter(svc)

	if err := svc.Login(context.Background(), "u", "u", "p"); err != nil {
		t.Fatalf("Login err: %v", err)
	}
	cred, err := repo.Get(context.Background(), "u", extSysUserCache.VpnCasSysCode)
	if err != nil || cred == nil || !strings.Contains(cred.Token, testVpnCookieKey) {
		t.Fatalf("登录后应持久化 cookies, cred=%v err=%v", cred, err)
	}
}

func TestLoginFlowErrorPropagates(t *testing.T) {
	stub := &flowGatewayStub{loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
		return nil, errors.New("upstream down")
	}}
	svc, _ := newTestService(stub, newMemSysCredRepo())
	if err := svc.Login(context.Background(), "u", "u", "p"); err == nil {
		t.Fatal("上游失败应向上返回错误")
	}
}

func TestSyncCookies(t *testing.T) {
	stub := &flowGatewayStub{syncFunc: func(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error) {
		return []byte("JSESSIONID=abc; SERVERID=pc"), nil
	}}
	svc, _ := newTestService(stub, newMemSysCredRepo())

	got := svc.SyncCookies(context.Background(), "u", "u", "p", map[string]string{}, "jwxt.ahut.edu.cn", "http", "/")
	if got["JSESSIONID"] != "abc" {
		t.Errorf("SyncCookies 应返回同步后的 cookie, got %v", got)
	}
}

// ---------- EnsureSession ----------

func TestEnsureSessionUsesCachedCookies(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("u", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
		return nil, errors.New("不应触发登录")
	}}
	svc, _ := newTestService(stub, repo)
	_ = NewJwxtAppAdapter(svc)

	cookies, err := svc.EnsureSession(context.Background(), "u", "u", "p")
	if err != nil {
		t.Fatalf("EnsureSession err: %v", err)
	}
	if cookies[testVpnCookieKey] != "ticket-abc" {
		t.Errorf("应返回缓存 cookies, got %v", cookies)
	}
	if stub.loginCount != 0 {
		t.Errorf("有效缓存不应触发登录, loginCount=%d", stub.loginCount)
	}
}

// TestEnsureSessionReturnsIndependentCopy 验证 EnsureSession 返回独立副本：
// 凭证缺失时并发调用者共享 singleflight 的 fn 结果（同一 cookies map），
// 而调用方（cookieSync/refreshCookies 等）会写入该 map；若共享同一底层 map，
// 修改一个调用者的结果会污染另一个，最终并发写触发 concurrent map writes。
func TestEnsureSessionReturnsIndependentCopy(t *testing.T) {
	repo := newMemSysCredRepo() // 无凭证 → 走 Login 分支（fn 慢，扩大共享窗口）
	stub := &flowGatewayStub{loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
		time.Sleep(200 * time.Millisecond)
		return validVPNCookies(), nil
	}}
	svc, _ := newTestService(stub, repo)
	_ = NewJwxtAppAdapter(svc)

	start := make(chan struct{})
	var wg sync.WaitGroup
	results := make([]map[string]string, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			c, err := svc.EnsureSession(context.Background(), "u", "u", "p")
			if err == nil {
				results[i] = c
			}
		}(i)
	}
	close(start)
	wg.Wait()

	for i, c := range results {
		if len(c) == 0 {
			t.Fatalf("EnsureSession[%d] 失败", i)
		}
	}
	results[0]["wrdvpn_upstream_ip"] = "10.83.0.3"
	for i := 1; i < len(results); i++ {
		if _, ok := results[i]["wrdvpn_upstream_ip"]; ok {
			t.Fatal("EnsureSession 应返回独立副本，修改一个调用者的结果不应影响另一个")
		}
	}
}

// TestEnsureSessionConcurrentWriters 多 goroutine 并发写入 EnsureSession 返回的 cookies：
// 修复前共享同一 map，并发写会触发 runtime fatal concurrent map writes。
func TestEnsureSessionConcurrentWriters(t *testing.T) {
	repo := newMemSysCredRepo() // 无凭证 → 走 Login 分支（fn 慢，确保并发共享）
	stub := &flowGatewayStub{loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
		time.Sleep(200 * time.Millisecond)
		return validVPNCookies(), nil
	}}
	svc, _ := newTestService(stub, repo)
	_ = NewJwxtAppAdapter(svc)

	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			cookies, err := svc.EnsureSession(context.Background(), "u", "u", "p")
			if err != nil {
				return
			}
			for j := 0; j < 50; j++ {
				cookies["k"] = "v"
			}
		}()
	}
	close(start)
	wg.Wait()
}

func TestEnsureSessionNoCredTriggersLogin(t *testing.T) {
	stub := &flowGatewayStub{loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
		return validVPNCookies(), nil
	}}
	svc, _ := newTestService(stub, newMemSysCredRepo())

	cookies, err := svc.EnsureSession(context.Background(), "u", "u", "p")
	if err != nil {
		t.Fatalf("EnsureSession err: %v", err)
	}
	if cookies[testVpnCookieKey] != "ticket-abc" {
		t.Errorf("无凭证应触发登录并返回 cookies, got %v", cookies)
	}
	if stub.loginCount != 1 {
		t.Errorf("无凭证应触发登录, loginCount=%d", stub.loginCount)
	}
}

func TestEnsureSessionExpiredTriggersLogin(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("u", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix() - int64(sessionTTL.Seconds()) - 1,
	})
	stub := &flowGatewayStub{loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
		return validVPNCookies(), nil
	}}
	svc, _ := newTestService(stub, repo)
	_ = NewJwxtAppAdapter(svc)

	if _, err := svc.EnsureSession(context.Background(), "u", "u", "p"); err != nil {
		t.Fatalf("EnsureSession err: %v", err)
	}
	if stub.loginCount != 1 {
		t.Errorf("TTL 过期应触发重登, loginCount=%d", stub.loginCount)
	}
}

func TestEnsureSessionParseErrorTriggersLogin(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("u", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     "not-json",
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
		return validVPNCookies(), nil
	}}
	svc, _ := newTestService(stub, repo)
	_ = NewJwxtAppAdapter(svc)

	if _, err := svc.EnsureSession(context.Background(), "u", "u", "p"); err != nil {
		t.Fatalf("EnsureSession err: %v", err)
	}
	if stub.loginCount != 1 {
		t.Errorf("解析失败应触发重登, loginCount=%d", stub.loginCount)
	}
}

func TestEnsureSessionLoginFailure(t *testing.T) {
	stub := &flowGatewayStub{loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
		return nil, errors.New("login failed")
	}}
	svc, _ := newTestService(stub, newMemSysCredRepo())

	if _, err := svc.EnsureSession(context.Background(), "u", "u", "p"); err == nil {
		t.Fatal("登录失败应向上返回错误")
	}
}

func TestReLogin(t *testing.T) {
	stub := &flowGatewayStub{loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
		return validVPNCookies(), nil
	}}
	repo := newMemSysCredRepo()
	svc, _ := newTestService(stub, repo)
	_ = NewJwxtAppAdapter(svc)

	if err := svc.reLogin(context.Background(), "u", "u", "p"); err != nil {
		t.Fatalf("reLogin err: %v", err)
	}
	if stub.loginCount != 1 {
		t.Errorf("reLogin 应触发登录, loginCount=%d", stub.loginCount)
	}
	cred, _ := repo.Get(context.Background(), "u", extSysUserCache.VpnCasSysCode)
	if cred == nil || cred.Token == "" {
		t.Fatal("reLogin 后应持久化新凭证")
	}
}

func TestReLoginErrorPropagates(t *testing.T) {
	stub := &flowGatewayStub{loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
		return nil, errors.New("login failed")
	}}
	svc, _ := newTestService(stub, newMemSysCredRepo())
	if err := svc.reLogin(context.Background(), "u", "u", "p"); err == nil {
		t.Fatal("reLogin 失败应向上返回错误")
	}
}

func TestRefreshCookiesMergesFresh(t *testing.T) {
	stub := &flowGatewayStub{loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
		return validVPNCookies(), nil
	}}
	svc, _ := newTestService(stub, newMemSysCredRepo())

	cookies := map[string]string{"old": "1"}
	if err := svc.refreshCookies(context.Background(), "u", "u", "p", cookies); err != nil {
		t.Fatalf("refreshCookies err: %v", err)
	}
	if cookies[testVpnCookieKey] != "ticket-abc" {
		t.Errorf("refreshCookies 应合并新 cookies, got %v", cookies)
	}
	if cookies["old"] != "1" {
		t.Errorf("refreshCookies 不应清除已有键")
	}
}

// ---------- loginViaSSO ----------

func TestLoginViaSSOSuccess(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{
		syncFunc: queueSync([]byte("JSESSIONID=pre; SERVERID=pc"), []byte("JSESSIONID=post")),
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return jwxtLoggedInBody(), nil
		},
	}
	_, adapter := newTestService(stub, repo)

	got, err := adapter.loginViaSSO(context.Background(), "vpnU", "vpnU", "vpnP", validVPNCookies())
	if err != nil {
		t.Fatalf("loginViaSSO err: %v", err)
	}
	if got["JSESSIONID"] != "post" {
		t.Errorf("SSO 成功应返回 post-auth 会话, got %v", got)
	}
	if stub.syncCount != 2 {
		t.Errorf("SSO 应 pre+post 各同步一次, syncCount=%d", stub.syncCount)
	}
}

func TestLoginViaSSOFailsOnLoginPage(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return []byte(`<html><title>登录</title></html>`), nil
		},
	}
	_, adapter := newTestService(stub, repo)

	if _, err := adapter.loginViaSSO(context.Background(), "vpnU", "vpnU", "vpnP", validVPNCookies()); err == nil {
		t.Fatal("SSO 未生效应返回错误")
	}
}

func TestLoginViaSSOProxyError(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return nil, errors.New("upstream down")
		},
	}
	_, adapter := newTestService(stub, repo)

	if _, err := adapter.loginViaSSO(context.Background(), "vpnU", "vpnU", "vpnP", validVPNCookies()); err == nil {
		t.Fatal("SSO 触发请求失败应向上返回错误")
	}
}

// ---------- loginVPNWithCreds ----------

func TestLoginVPNWithCredsSSOPriority(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{
		syncFunc: queueSync([]byte("JSESSIONID=pre"), []byte("JSESSIONID=post")),
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return jwxtLoggedInBody(), nil
		},
	}
	_, adapter := newTestService(stub, repo)

	got, err := adapter.LoginVPN(context.Background(), "vpnU", "account", "pass", "vpnU", "vpnP")
	if err != nil {
		t.Fatalf("loginVPNWithCreds err: %v", err)
	}
	if got["JSESSIONID"] != "post" {
		t.Errorf("SSO 优先应返回 post-auth 会话, got %v", got)
	}
	if stub.proxyCount != 1 {
		t.Errorf("SSO 成功不应触发表单登录, proxyCount=%d", stub.proxyCount)
	}
}

func TestLoginVPNWithCredsFormFallback(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{
		syncFunc: queueSync([]byte("JSESSIONID=pre"), []byte("JSESSIONID=post")),
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			if strings.Contains(url, "/cas/login") {
				return []byte(`<html><title>登录</title></html>`), nil // SSO 失败
			}
			return jwxtLoggedInBody(), nil // 表单登录成功
		},
	}
	_, adapter := newTestService(stub, repo)

	got, err := adapter.LoginVPN(context.Background(), "vpnU", "account", "pass", "vpnU", "vpnP")
	if err != nil {
		t.Fatalf("loginVPNWithCreds err: %v", err)
	}
	if got["JSESSIONID"] != "post" {
		t.Errorf("表单回退应返回 post-auth 会话, got %v", got)
	}
	if stub.proxyCount != 2 {
		t.Errorf("SSO 失败应回退表单登录, proxyCount=%d", stub.proxyCount)
	}
}

func TestLoginVPNWithCredsNoPasswordNoFormFallback(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return []byte(`<html><title>登录</title></html>`), nil // SSO 失败
		},
	}
	_, adapter := newTestService(stub, repo)

	got, err := adapter.LoginVPN(context.Background(), "vpnU", "account", "", "vpnU", "vpnP")
	if err == nil {
		t.Fatal("password 为空且 SSO 失败应直接报错")
	}
	if got != nil {
		t.Errorf("失败不应返回 cookies, got %v", got)
	}
	if appErrCode(err) != apperror.ErrCodeUpstreamError {
		t.Errorf("应返回 ErrCodeUpstreamError, got %v", appErrCode(err))
	}
	if stub.proxyCount != 1 {
		t.Errorf("password 为空不应回退表单, proxyCount=%d", stub.proxyCount)
	}
}

// ---------- loginViaForm ----------

func TestLoginViaFormLoginFailed(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return []byte(`<html><title>登录</title><form><input name="userAccount"></form></html>`), nil
		},
	}
	_, adapter := newTestService(stub, repo)

	if _, err := adapter.loginViaForm(context.Background(), "vpnU", "account", "pass", "vpnU", "vpnP", validVPNCookies()); err == nil {
		t.Fatal("登录页响应应返回 ErrCodeLoginFailed")
	}
}

func TestLoginViaFormVPNLoginPageRetry(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	var stub *flowGatewayStub
	stub = &flowGatewayStub{
		loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
			return validVPNCookies(), nil
		},
		syncFunc: queueSync([]byte("JSESSIONID=pre"), []byte("JSESSIONID=post")),
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			if stub.proxyCount == 1 {
				return vpnLoginPageBody(), nil // VPN 会话失效
			}
			return jwxtLoggedInBody(), nil // 重登后登录成功
		},
	}
	_, adapter := newTestService(stub, repo)

	got, err := adapter.loginViaForm(context.Background(), "vpnU", "account", "pass", "vpnU", "vpnP", validVPNCookies())
	if err != nil {
		t.Fatalf("loginViaForm err: %v", err)
	}
	if got["JSESSIONID"] != "post" {
		t.Errorf("VPN 登录页应清凭证重登后重试, got %v", got)
	}
	if stub.loginCount != 1 {
		t.Errorf("VPN 登录页应触发重登, loginCount=%d", stub.loginCount)
	}
	if stub.proxyCount != 2 {
		t.Errorf("应重试一次登录 POST, proxyCount=%d", stub.proxyCount)
	}
}

// ---------- Proxy 重试编排 ----------

func TestProxyDirectHit(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
		return []byte("ok"), nil
	}}
	svc, _ := newTestService(stub, repo)
	_ = NewJwxtAppAdapter(svc)

	body, err := svc.Proxy(context.Background(), VpnProxyRequest{
		UserID: "vpnU", VpnUser: "vpnU", VpnPass: "vpnP", Method: "GET", URL: "https://vpncas.example/http/xx/a.do",
		IsExpired: jwxtDomain.IsJwxtSessionExpired,
	})
	if err != nil {
		t.Fatalf("Proxy err: %v", err)
	}
	if string(body) != "ok" {
		t.Errorf("正常响应应直接返回, got %q", body)
	}
	if stub.proxyCount != 1 {
		t.Errorf("正常响应不应重试, proxyCount=%d", stub.proxyCount)
	}
}

func TestProxyVpnLoginPageClearsCredsAndRetries(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	var stub *flowGatewayStub
	stub = &flowGatewayStub{
		loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
			return validVPNCookies(), nil
		},
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			if stub.proxyCount == 1 {
				return vpnLoginPageBody(), nil
			}
			return []byte("ok"), nil
		},
	}
	svc, _ := newTestService(stub, repo)
	_ = NewJwxtAppAdapter(svc)

	body, err := svc.Proxy(context.Background(), VpnProxyRequest{
		UserID: "vpnU", VpnUser: "vpnU", VpnPass: "vpnP", Method: "GET", URL: "https://vpncas.example/http/xx/a.do",
	})
	if err != nil {
		t.Fatalf("Proxy err: %v", err)
	}
	if string(body) != "ok" {
		t.Errorf("登录页后应清凭证重登并重试, got %q", body)
	}
	if stub.proxyCount != 2 {
		t.Errorf("应重试一次, proxyCount=%d", stub.proxyCount)
	}
	if stub.loginCount != 1 {
		t.Errorf("登录页应触发重登, loginCount=%d", stub.loginCount)
	}
	if cred, _ := repo.Get(context.Background(), "vpnU", extSysUserCache.VpnCasSysCode); cred == nil || cred.Token == "" {
		t.Fatal("重登后应有新凭证")
	}
}

func TestProxyJwxtExpiredSSORelogin(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	var stub *flowGatewayStub
	stub = &flowGatewayStub{
		syncFunc: queueSync([]byte("JSESSIONID=pre"), []byte("JSESSIONID=new")),
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			if strings.Contains(url, "/cas/login") {
				return jwxtLoggedInBody(), nil // SSO 重登成功
			}
			if stub.proxyCount == 1 {
				return []byte(`<html><title>登录</title></html>`), nil // jwxt 会话过期
			}
			return []byte("ok"), nil
		},
	}
	svc, adapter := newTestService(stub, repo)

	body, err := svc.Proxy(context.Background(), VpnProxyRequest{
		UserID: "vpnU", VpnUser: "vpnU", VpnPass: "vpnP", Method: "GET", URL: "https://vpncas.example/http/xx/a.do",
		IsExpired: jwxtDomain.IsJwxtSessionExpired,
		ReLogin: func(ctx context.Context) (map[string]string, error) {
			return adapter.LoginVPN(ctx, "vpnU", "account", "pass", "vpnU", "vpnP")
		},
	})
	if err != nil {
		t.Fatalf("Proxy err: %v", err)
	}
	if string(body) != "ok" {
		t.Errorf("jwxt 会话过期应 SSO 重登后重试, got %q", body)
	}
	if stub.proxyCount != 3 {
		t.Errorf("应 casURL 触发 + 业务请求重试, proxyCount=%d", stub.proxyCount)
	}
}

func TestProxyExhaustsRetries(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{
		loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
			return validVPNCookies(), nil
		},
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return vpnLoginPageBody(), nil
		},
	}
	svc, _ := newTestService(stub, repo)
	_ = NewJwxtAppAdapter(svc)

	_, err := svc.Proxy(context.Background(), VpnProxyRequest{
		UserID: "vpnU", VpnUser: "vpnU", VpnPass: "vpnP", Method: "GET", URL: "https://vpncas.example/http/xx/a.do",
	})
	if err == nil {
		t.Fatal("持续过期应返回 Unauthorized")
	}
	if appErrCode(err) != apperror.ErrCodeUnauthorized {
		t.Errorf("应返回 ErrCodeUnauthorized, got %v", appErrCode(err))
	}
	if stub.proxyCount != 5 {
		t.Errorf("应重试 5 次, proxyCount=%d", stub.proxyCount)
	}
}

// ---------- LoginJwxtApp / JwxtAppRequest ----------

const testJwxtAppTokenHTML = `<script>window.location.href='//jwxtapp.ahut.edu.cn/sjd/#/casLogin?token=JWT-TOKEN&userType=2'</script>`

func TestLoginJwxtAppSuccess(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
		return []byte(testJwxtAppTokenHTML), nil
	}}
	svc, _ := newTestService(stub, repo)
	appAdapter := NewJwxtAppAdapter(svc)

	token, err := appAdapter.LoginJwxtApp(context.Background(), "vpnU", "vpnU", "vpnP")
	if err != nil {
		t.Fatalf("LoginJwxtApp err: %v", err)
	}
	if token != "JWT-TOKEN" {
		t.Errorf("token = %q, want JWT-TOKEN", token)
	}
}

func TestLoginJwxtAppRetryAfterReLogin(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	var stub *flowGatewayStub
	stub = &flowGatewayStub{
		loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
			return validVPNCookies(), nil
		},
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			if stub.proxyCount == 1 {
				return []byte(`<html><title>Login - 安徽工业大学</title></html>`), nil // 旧 ticket 失效
			}
			return []byte(testJwxtAppTokenHTML), nil
		},
	}
	svc, _ := newTestService(stub, repo)
	appAdapter := NewJwxtAppAdapter(svc)

	token, err := appAdapter.LoginJwxtApp(context.Background(), "vpnU", "vpnU", "vpnP")
	if err != nil {
		t.Fatalf("LoginJwxtApp err: %v", err)
	}
	if token != "JWT-TOKEN" {
		t.Errorf("重登后应返回 token, got %q", token)
	}
	if stub.loginCount < 1 {
		t.Errorf("应至少触发 1 次重登, loginCount=%d", stub.loginCount)
	}
}

func TestLoginJwxtAppRetryFails(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{
		loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
			return validVPNCookies(), nil
		},
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return []byte(`<html><title>Login - 安徽工业大学</title></html>`), nil
		},
	}
	svc, _ := newTestService(stub, repo)
	appAdapter := NewJwxtAppAdapter(svc)

	if _, err := appAdapter.LoginJwxtApp(context.Background(), "vpnU", "vpnU", "vpnP"); err == nil {
		t.Fatal("重试后仍无 token 应返回错误")
	}
}

func TestJwxtAppRequest(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
		return []byte(`{"code":"1","Msg":"success"}`), nil
	}}
	svc, _ := newTestService(stub, repo)
	appAdapter := NewJwxtAppAdapter(svc)

	body, err := appAdapter.JwxtAppRequest(context.Background(), "vpnU", "vpnU", "vpnP", "/student/termGPA", nil, "JWT-TOKEN")
	if err != nil {
		t.Fatalf("JwxtAppRequest err: %v", err)
	}
	if string(body) != `{"code":"1","Msg":"success"}` {
		t.Errorf("body = %q", body)
	}
	if stub.proxyCount != 1 {
		t.Errorf("正常响应不应触发重登, proxyCount=%d", stub.proxyCount)
	}
}

func TestJwxtAppRequestUnauthorizedRetry(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	var stub *flowGatewayStub
	stub = &flowGatewayStub{
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			if strings.Contains(url, "/cas/login") {
				return []byte(testJwxtAppTokenHTML), nil // 重登换新 token
			}
			if stub.proxyCount == 1 {
				return []byte(`{"code":"401","Msg":"非法访问"}`), nil
			}
			return []byte(`{"code":"1","Msg":"success"}`), nil
		},
	}
	svc, _ := newTestService(stub, repo)
	appAdapter := NewJwxtAppAdapter(svc)

	body, err := appAdapter.JwxtAppRequest(context.Background(), "vpnU", "vpnU", "vpnP", "/student/termGPA", nil, "stale-token")
	if err != nil {
		t.Fatalf("JwxtAppRequest err: %v", err)
	}
	if string(body) != `{"code":"1","Msg":"success"}` {
		t.Errorf("401 应重登后重试, body = %q", body)
	}
	if stub.proxyCount != 3 {
		t.Errorf("应业务请求 + SSO + 业务请求共 3 次, proxyCount=%d", stub.proxyCount)
	}
}

// ---------- cookieSync 缺口补齐 ----------

func TestCookieSyncEmptyResultNotCached(t *testing.T) {
	stub := &flowGatewayStub{} // CookieSyncRequest 返回空体
	svc, _ := newTestService(stub, newMemSysCredRepo())

	if out := svc.cookieSync(context.Background(), "u", "u", "p", map[string]string{}, "h", "http", "/", false); out != nil {
		t.Fatalf("空同步结果应返回 nil, got %v", out)
	}
	svc.cookieSync(context.Background(), "u", "u", "p", map[string]string{}, "h", "http", "/", false)
	if stub.syncCount != 2 {
		t.Errorf("空结果不应缓存, 应再次请求上游, syncCount=%d", stub.syncCount)
	}
}

func TestCookieSyncRequestErrorNotCached(t *testing.T) {
	stub := &flowGatewayStub{syncFunc: func(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error) {
		return nil, errors.New("upstream down")
	}}
	svc, _ := newTestService(stub, newMemSysCredRepo())

	if out := svc.cookieSync(context.Background(), "u", "u", "p", map[string]string{}, "h", "http", "/", false); out != nil {
		t.Fatalf("同步请求失败应返回 nil, got %v", out)
	}
	svc.cookieSync(context.Background(), "u", "u", "p", map[string]string{}, "h", "http", "/", false)
	if stub.syncCount != 2 {
		t.Errorf("请求失败不应缓存, 应再次请求上游, syncCount=%d", stub.syncCount)
	}
}

func TestCookieSyncLoginPageRefresh(t *testing.T) {
	repo := newMemSysCredRepo()
	stub := &flowGatewayStub{
		loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
			return validVPNCookies(), nil
		},
		syncFunc: queueSync(vpnLoginPageBody(), []byte("JSESSIONID=new")),
	}
	svc, _ := newTestService(stub, repo)
	_ = NewJwxtAppAdapter(svc)

	out := svc.cookieSync(context.Background(), "u", "u", "p", map[string]string{}, "jwxt.ahut.edu.cn", "http", "/", false)
	if out["JSESSIONID"] != "new" {
		t.Fatalf("登录页应重登后重新同步, got %v", out)
	}
	if stub.syncCount != 2 {
		t.Errorf("登录页应重新同步一次, syncCount=%d", stub.syncCount)
	}
	if stub.loginCount != 1 {
		t.Errorf("登录页应触发重登, loginCount=%d", stub.loginCount)
	}
}

func TestCookieSyncCacheExpiry(t *testing.T) {
	stub := &flowGatewayStub{syncFunc: func(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error) {
		return []byte("JSESSIONID=abc"), nil
	}}
	svc, _ := newTestService(stub, newMemSysCredRepo())
	svc.syncTTL = 50 * time.Millisecond

	svc.cookieSync(context.Background(), "u", "u", "p", map[string]string{}, "h", "http", "/", false)
	time.Sleep(60 * time.Millisecond)
	svc.cookieSync(context.Background(), "u", "u", "p", map[string]string{}, "h", "http", "/", false)

	if stub.syncCount != 2 {
		t.Errorf("缓存过期应重新同步, syncCount=%d", stub.syncCount)
	}
}

func TestProxyMutationTransportFailureMarksEffectUnknown(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{Token: testVPNSessionCookie, UpdatedAt: time.Now().Unix()})
	stub := &flowGatewayStub{proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
		return nil, errors.New("response lost")
	}}
	svc, _ := newTestService(stub, repo)

	_, err := svc.Proxy(context.Background(), VpnProxyRequest{
		UserID: "vpnU", VpnUser: "vpnU", VpnPass: "vpnP", Method: "GET", URL: "https://vpncas.example/http/mutation", Mutation: true,
	})

	if !operationoutcome.IsEffectUnknown(err) {
		t.Fatalf("post-dispatch mutation transport failure must be effect-unknown, got %v", err)
	}
	if stub.proxyCount != 1 {
		t.Fatalf("transport failure must not be replayed, proxyCount=%d", stub.proxyCount)
	}
}

func TestProxyReadTransportFailureRemainsOrdinary(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{Token: testVPNSessionCookie, UpdatedAt: time.Now().Unix()})
	stub := &flowGatewayStub{proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
		return nil, errors.New("response lost")
	}}
	svc, _ := newTestService(stub, repo)

	_, err := svc.Proxy(context.Background(), VpnProxyRequest{
		UserID: "vpnU", VpnUser: "vpnU", VpnPass: "vpnP", Method: "GET", URL: "https://vpncas.example/http/read",
	})

	if err == nil || operationoutcome.IsEffectUnknown(err) {
		t.Fatalf("read transport failure must remain ordinary, got %v", err)
	}
	if stub.proxyCount != 1 {
		t.Fatalf("transport failure must not be replayed, proxyCount=%d", stub.proxyCount)
	}
}

func TestProxyMutationPreparationFailureIsNotEffectUnknown(t *testing.T) {
	stub := &flowGatewayStub{loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
		return nil, errors.New("login rejected before business dispatch")
	}}
	svc, _ := newTestService(stub, newMemSysCredRepo())

	_, err := svc.Proxy(context.Background(), VpnProxyRequest{
		UserID: "vpnU", VpnUser: "vpnU", VpnPass: "vpnP", Method: "GET", URL: "https://vpncas.example/http/mutation", Mutation: true,
	})

	if err == nil || operationoutcome.IsEffectUnknown(err) {
		t.Fatalf("pre-dispatch preparation failure must remain known-not-dispatched, got %v", err)
	}
	if stub.proxyCount != 0 {
		t.Fatalf("pre-dispatch failure must perform zero business dispatches, proxyCount=%d", stub.proxyCount)
	}
}

func TestProxyMutationExplicitLoginPageCanRetry(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{Token: testVPNSessionCookie, UpdatedAt: time.Now().Unix()})
	var stub *flowGatewayStub
	stub = &flowGatewayStub{
		loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
			return validVPNCookies(), nil
		},
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			if stub.proxyCount == 1 {
				return vpnLoginPageBody(), nil
			}
			return []byte("ok"), nil
		},
	}
	svc, _ := newTestService(stub, repo)

	body, err := svc.Proxy(context.Background(), VpnProxyRequest{
		UserID: "vpnU", VpnUser: "vpnU", VpnPass: "vpnP", Method: "GET", URL: "https://vpncas.example/http/mutation", Mutation: true,
	})

	if err != nil || string(body) != "ok" {
		t.Fatalf("explicit login page proves rejection and permits retry, body=%q err=%v", body, err)
	}
	if stub.proxyCount != 2 {
		t.Fatalf("expected exactly one safe replay after explicit login page, proxyCount=%d", stub.proxyCount)
	}
}
