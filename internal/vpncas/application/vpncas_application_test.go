package application

import (
	"context"
	"encoding/base64"
	"sync/atomic"
	"testing"
	"time"

	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/vpncas/cas"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/ttlcache"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

func TestIsJwxtLoggedInBody(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{
			name: "已登录主框架页",
			body: `<html><title>教学一体化服务平台</title><iframe src="/jsxsd/framework/xsMain_new.jsp"></iframe></html>`,
			want: true,
		},
		{
			name: "已登录含 xsMain.jsp",
			body: `<html><title>教学一体化服务平台</title><iframe src="/jsxsd/framework/xsMain.jsp"></iframe></html>`,
			want: true,
		},
		{
			name: "登录页",
			body: `<html><title>登录</title><form><input name="userAccount"></form></html>`,
			want: false,
		},
		{
			name: "空响应",
			body: ``,
			want: false,
		},
		{
			name: "普通页面(无特征)",
			body: `<html><body>hello</body></html>`,
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isJwxtLoggedInBody([]byte(tt.body)); got != tt.want {
				t.Errorf("isJwxtLoggedInBody() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsJwxtSessionExpired(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{
			name: "登录页标题",
			body: `<html><title>登录</title></html>`,
			want: true,
		},
		{
			name: "LoginToXk 重定向",
			body: `<script>window.location='LoginToXk'</script>`,
			want: true,
		},
		{
			name: "请先登录系统",
			body: `<html>请先登录系统</html>`,
			want: true,
		},
		{
			name: "已登录成绩页",
			body: `<html><title>成绩查询</title><table>...</table></html>`,
			want: false,
		},
		{
			name: "空响应",
			body: ``,
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsJwxtSessionExpired([]byte(tt.body)); got != tt.want {
				t.Errorf("IsJwxtSessionExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}

func syntheticJWTFixture() string {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS512","typ":"JWT"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"aud":"synthetic-test","exp":4102444800}`))
	signature := base64.RawURLEncoding.EncodeToString([]byte("synthetic-signature-not-a-secret"))
	return header + "." + payload + "." + signature
}

// TestJwxtAppTokenRe 验证 loginSso 返回 HTML 中 token 提取逻辑。
// 使用运行时生成的 synthetic JWT，避免把抓取到的真实形态 credential fixture 固化进仓库。
func TestJwxtAppTokenRe(t *testing.T) {
	want := syntheticJWTFixture()
	sample := `<script>
var __vpn_hostname_data = "vpncas.ahut.edu.cn";
</script>
<script src="/wengine-vpn/js/main.js?ver=synthetic" charset="utf-8"></script> <script language='javascript'>vpn_eval((function(){
window.location.href='//jwxtapp.ahut.edu.cn/sjd/#/casLogin?token=` + want + `&userType=2&toMenu=null&ywid=null&toParamId=null'

}
).toString().slice(12, -2),"");</script>`

	m := jwxtAppTokenRe.FindStringSubmatch(sample)
	if len(m) < 2 {
		t.Fatal("未提取到 token")
	}
	if m[1] != want {
		t.Errorf("token 提取错误\ngot  %s\nwant %s", m[1], want)
	}
}

func TestJwxtAppTokenReRejectsLoginPage(t *testing.T) {
	tests := []string{
		`<html><title>Login - 安徽工业大学</title></html>`, // CAS 登录页(未登录)
		``,
		`<html>普通页面</html>`,
	}
	for _, body := range tests {
		if m := jwxtAppTokenRe.FindStringSubmatch(body); len(m) >= 2 {
			t.Errorf("不应提取到 token: %s", body[:min(len(body), 40)])
		}
	}
}

func TestIsJwxtAppUnauthorized(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{name: "token 失效", body: `{"code":"401","Msg":"非法访问：/FindSch_Int","data":""}`, want: true},
		{name: "正常响应", body: `{"code":"1","Msg":"success","data":[]}`, want: false},
		{name: "非 JSON", body: `not json`, want: false},
		{name: "空响应", body: ``, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isJwxtAppUnauthorized([]byte(tt.body)); got != tt.want {
				t.Errorf("isJwxtAppUnauthorized() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMergeCookieMaps(t *testing.T) {
	a := map[string]string{"JSESSIONID": "abc", "keep": "1"}
	b := map[string]string{"SERVERID_jwxt": "pc121"}
	c := map[string]string{"JSESSIONID": "def"}

	got := mergeCookieMaps(a, b, c)
	if got["JSESSIONID"] != "def" {
		t.Errorf("后者应覆盖前者: got %q", got["JSESSIONID"])
	}
	if got["SERVERID_jwxt"] != "pc121" {
		t.Errorf("应包含 b 的键: got %q", got["SERVERID_jwxt"])
	}
	if got["keep"] != "1" {
		t.Errorf("应保留 a 的键: got %q", got["keep"])
	}
}

func TestBuildJwxtVPNURL(t *testing.T) {
	// 已含 /jsxsd 前缀不应重复
	u1 := vpncasDomain.BuildJwxtURL(vpncasDomain.LoginToXkPath, nil)
	wantPrefix := "https://vpncas.ahut.edu.cn/http/" + vpncasDomain.VpnHashMapping["jwxt"].Hash + "/jsxsd/xk/LoginToXk"
	if u1 != wantPrefix {
		t.Errorf("BuildJwxtURL(LoginToXkPath) = %q, want %q", u1, wantPrefix)
	}

	// 无 /jsxsd 前缀应自动补充
	u2 := vpncasDomain.BuildJwxtURL("/kscj/cjcx_list", map[string]string{"kksj": "2026-2027-1"})
	if len(u2) <= len(wantPrefix) || u2[:len("https://vpncas.ahut.edu.cn/http/"+vpncasDomain.VpnHashMapping["jwxt"].Hash+"/jsxsd/kscj/cjcx_list")] != "https://vpncas.ahut.edu.cn/http/"+vpncasDomain.VpnHashMapping["jwxt"].Hash+"/jsxsd/kscj/cjcx_list" {
		t.Errorf("BuildJwxtURL 自动补 /jsxsd 失败: %q", u2)
	}
}

func TestExtractIdToken(t *testing.T) {
	want := syntheticJWTFixture()
	payload := `{"idToken":"` + want + `"}`
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS512"}`))
	encodedPayload := base64.RawURLEncoding.EncodeToString([]byte(payload))
	ticket := header + "." + encodedPayload + ".synthetic-signature"

	idToken, err := cas.ExtractIdToken(ticket)
	if err != nil {
		t.Fatalf("extractIdToken err: %v", err)
	}
	if idToken != want {
		t.Errorf("idToken = %q", idToken)
	}
}

func TestExtractIdTokenMissing(t *testing.T) {
	payload := `{"other":"value"}`
	ticket := "h." + base64.RawURLEncoding.EncodeToString([]byte(payload)) + ".s"
	if _, err := cas.ExtractIdToken(ticket); err == nil {
		t.Error("expected error for missing idToken")
	}
}

type syncGatewayStub struct {
	triggerCount int32
	syncCount    int32
	syncBody     []byte
	bodyQueue    [][]byte
}

func (s *syncGatewayStub) LoginFlow(context.Context, string, string) (map[string]string, error) {
	return nil, nil
}

func (s *syncGatewayStub) CookieSyncRequest(context.Context, map[string]string, string, string, string) ([]byte, error) {
	n := atomic.AddInt32(&s.syncCount, 1)
	if len(s.bodyQueue) > 0 {
		idx := int(n - 1)
		if idx >= len(s.bodyQueue) {
			idx = len(s.bodyQueue) - 1
		}
		return s.bodyQueue[idx], nil
	}
	if s.syncBody != nil {
		return s.syncBody, nil
	}
	time.Sleep(20 * time.Millisecond)
	return nil, nil
}

func (s *syncGatewayStub) ProxyRequest(context.Context, string, string, map[string]string, map[string]string, map[string]string) ([]byte, error) {
	return nil, nil
}

func (s *syncGatewayStub) TriggerSession(context.Context, map[string]string, string, string) {
	atomic.AddInt32(&s.triggerCount, 1)
}

func (s *syncGatewayStub) GetLocation(context.Context, map[string]string, string) (string, error) {
	return "", nil
}

var _ client.VpnCasGateway = (*syncGatewayStub)(nil)

// fakeSysCredRepo 凭证仓库替身，仅用于避免缓存命中测试触碰真实 Redis。
type fakeSysCredRepo struct{}

func (f *fakeSysCredRepo) Get(ctx context.Context, userID, sysCode string) (*extSysUserCache.SysCredential, error) {
	return nil, nil
}

func (f *fakeSysCredRepo) All(ctx context.Context, userID string) (extSysUserCache.SysCredentials, error) {
	return nil, nil
}

func (f *fakeSysCredRepo) Set(ctx context.Context, userID, sysCode, token string) error {
	return nil
}

func (f *fakeSysCredRepo) Delete(ctx context.Context, userID, sysCode string) error {
	return nil
}

func (f *fakeSysCredRepo) GetElectricityCredential(ctx context.Context) (map[string]string, error) {
	return nil, nil
}

func (f *fakeSysCredRepo) SetElectricityCredential(ctx context.Context, cookies map[string]string) error {
	return nil
}

var _ extSysUserCache.SysCredentialRepoInterface = (*fakeSysCredRepo)(nil)

func TestCookieSyncConcurrentRequestsShareUpstreamCall(t *testing.T) {
	stub := &syncGatewayStub{}
	svc := &Service{vpnClient: stub, syncCache: ttlcache.New[map[string]string](0), syncTTL: time.Minute}

	const requestCount = 8
	done := make(chan struct{}, requestCount)
	for i := 0; i < requestCount; i++ {
		go func() {
			svc.cookieSync(context.Background(), "user", "user", "pass", map[string]string{}, "jwxt.ahut.edu.cn", "http", "/", false)
			done <- struct{}{}
		}()
	}
	for i := 0; i < requestCount; i++ {
		<-done
	}

	if got := atomic.LoadInt32(&stub.triggerCount); got != 1 {
		t.Fatalf("TriggerSession calls = %d, want 1", got)
	}
	if got := atomic.LoadInt32(&stub.syncCount); got != 1 {
		t.Fatalf("CookieSyncRequest calls = %d, want 1", got)
	}
}

func TestCookieSyncSuccessCached(t *testing.T) {
	stub := &syncGatewayStub{syncBody: []byte("JSESSIONID=abc; SERVERID=pc")}
	svc := &Service{
		vpnClient:   stub,
		sysCredRepo: &fakeSysCredRepo{},
		syncCache:   ttlcache.New[map[string]string](0),
		syncTTL:     time.Minute,
	}

	svc.cookieSync(context.Background(), "user", "user", "pass", map[string]string{}, "jwxt.ahut.edu.cn", "http", "/", false)
	svc.cookieSync(context.Background(), "user", "user", "pass", map[string]string{}, "jwxt.ahut.edu.cn", "http", "/", false)

	if got := atomic.LoadInt32(&stub.syncCount); got != 1 {
		t.Fatalf("CookieSyncRequest calls = %d, want 1 (第二次应命中缓存)", got)
	}
}

// TestCookieSyncForceSkipsCache 登录流程的 post-auth 同步必须跳过缓存，避免返回登录前旧 cookie。
func TestCookieSyncForceSkipsCache(t *testing.T) {
	stub := &syncGatewayStub{bodyQueue: [][]byte{
		[]byte("JSESSIONID=old; SERVERID=pre"),
		[]byte("JSESSIONID=new; SERVERID=post"),
	}}
	svc := &Service{
		vpnClient:   stub,
		sysCredRepo: &fakeSysCredRepo{},
		syncCache:   ttlcache.New[map[string]string](0),
		syncTTL:     time.Minute,
	}

	svc.cookieSync(context.Background(), "user", "user", "pass", map[string]string{}, "jwxt.ahut.edu.cn", "http", "/", false)
	got := svc.cookieSync(context.Background(), "user", "user", "pass", map[string]string{}, "jwxt.ahut.edu.cn", "http", "/", true)

	if got["JSESSIONID"] != "new" {
		t.Fatalf("force 同步应返回登录后新 cookie, got %v", got)
	}
	if n := atomic.LoadInt32(&stub.syncCount); n != 2 {
		t.Fatalf("CookieSyncRequest calls = %d, want 2 (force 必须再次请求上游)", n)
	}
}

func TestExtractTicket(t *testing.T) {
	loc := "https://vpncas.ahut.edu.cn/https/xxx/page/index/index?redirect=true&ticket=eyJhbGciOiJIUzI1NiJ9.abc.def"
	if got := cas.ExtractTicket(loc); got != "eyJhbGciOiJIUzI1NiJ9.abc.def" {
		t.Errorf("extractTicket = %q", got)
	}
	if got := cas.ExtractTicket("https://example.com/no-ticket"); got != "" {
		t.Errorf("extractTicket empty = %q", got)
	}
	if got := cas.ExtractTicket("not a url"); got != "" {
		t.Errorf("extractTicket invalid = %q", got)
	}
}
