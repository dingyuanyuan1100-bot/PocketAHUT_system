package infrastructure

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/domye/campus/internal/credential"
	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/internal/testutil"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/apperror"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubVPNSession struct {
	gotUser, gotAccount, gotPass string
	cookies                      map[string]string
	err                          error
	synced                       map[string]string
}

func (s *stubVPNSession) EnsureSession(_ context.Context, userID, vpnUser, vpnPass string) (map[string]string, error) {
	s.gotUser, s.gotAccount, s.gotPass = userID, vpnUser, vpnPass
	if vpnUser == "" && vpnPass == "" && s.cookies == nil {
		return nil, apperror.NewAppError(apperror.ErrCodeNotBound, "智慧校园凭证缺失，请重新绑定")
	}
	return s.cookies, s.err
}

func (s *stubVPNSession) FreshCookies(_ context.Context, _, _, _ string) (map[string]string, error) {
	return s.cookies, s.err
}

func (s *stubVPNSession) SyncCookies(_ context.Context, _, _, _ string, _ map[string]string, _, _, _ string) map[string]string {
	return s.synced
}

// injectCreds 将凭证注入到 context 中。
func injectCreds(ctx context.Context, account, password string) context.Context {
	creds := credential.SystemCredsMap{
		extSysUserCache.VpnCasSysCode: &credential.SystemCreds{
			Account:  account,
			Password: password,
		},
	}
	return credential.WithSystemCredsMap(ctx, creds)
}

func TestVPNTransportRewritesToTunnel(t *testing.T) {
	var gotPath, gotQuery, gotCookie string

	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		gotCookie = r.Header.Get("Cookie")
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(srv.Close)

	vpn := &stubVPNSession{cookies: map[string]string{"wengine_vpn_ticket": "t-1"}, synced: map[string]string{"dpai_cookie": "v-1"}}
	tr := NewVPNTransport(testutil.NewRoutingTransport(t, srv), vpn)

	ctx := dpaiDomain.WithUserID(context.Background(), "42")
	ctx = injectCreds(ctx, "20260001", "pw")
	req, err := http.NewRequestWithContext(ctx,
		http.MethodPost, "https://dpai.ahut.edu.cn/api/application/authentication?x=1", nil)
	require.NoError(t, err)

	resp, err := tr.RoundTrip(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	hash := vpncasDomain.DomainToVpnHash(vpncasDomain.DpaiHost)
	assert.Equal(t, "/https/"+hash+"/api/application/authentication", gotPath)
	assert.Equal(t, "x=1", gotQuery)
	assert.Contains(t, gotCookie, "wengine_vpn_ticket=t-1")
	assert.Equal(t, "42", vpn.gotUser)
	assert.Equal(t, "20260001", vpn.gotAccount)
	assert.Equal(t, "pw", vpn.gotPass)
}

func TestVPNTransportRequiresUserID(t *testing.T) {
	tr := NewVPNTransport(testutil.ErrRoundTripper{}, &stubVPNSession{})

	req, err := http.NewRequest(http.MethodGet, "https://dpai.ahut.edu.cn/", nil)
	require.NoError(t, err)

	resp, err := tr.RoundTrip(req)
	if resp != nil {
		_ = resp.Body.Close()
	}
	require.Error(t, err)
	assert.Contains(t, err.Error(), "缺少用户标识")
}

func TestVPNTransportPropagatesResolveError(t *testing.T) {
	tr := NewVPNTransport(testutil.ErrRoundTripper{}, &stubVPNSession{})

	// 注入空凭证（触发 resolve 错误）
	ctx := dpaiDomain.WithUserID(context.Background(), "42")
	req, err := http.NewRequestWithContext(ctx,
		http.MethodGet, "https://dpai.ahut.edu.cn/", nil)
	require.NoError(t, err)

	resp, err := tr.RoundTrip(req)
	if resp != nil {
		_ = resp.Body.Close()
	}
	require.Error(t, err)
	assert.Contains(t, err.Error(), "凭证缺失")
}
