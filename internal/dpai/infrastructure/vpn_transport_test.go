package infrastructure

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/internal/testutil"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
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
	return s.cookies, s.err
}

func (s *stubVPNSession) FreshCookies(_ context.Context, _, _, _ string) (map[string]string, error) {
	return s.cookies, s.err
}

func (s *stubVPNSession) SyncCookies(_ context.Context, _, _, _ string, _ map[string]string, _, _, _ string) map[string]string {
	return s.synced
}

type stubCreds struct {
	account, password string
	err               error
	gotSysCode        string
}

func (s *stubCreds) ResolveByUserID(_ context.Context, _, sysCode, _ string) (string, string, error) {
	s.gotSysCode = sysCode
	return s.account, s.password, s.err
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
	creds := &stubCreds{account: "20260001", password: "pw"}
	tr := NewVPNTransport(testutil.NewRoutingTransport(t, srv), vpn, creds)

	req, err := http.NewRequestWithContext(
		dpaiDomain.WithUserID(context.Background(), "42"),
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
	assert.Equal(t, extSysUserCache.VpnCasSysCode, creds.gotSysCode)
}

func TestVPNTransportRequiresUserID(t *testing.T) {
	tr := NewVPNTransport(testutil.ErrRoundTripper{}, &stubVPNSession{}, &stubCreds{})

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
	creds := &stubCreds{err: errors.New("智慧校园未绑定")}
	tr := NewVPNTransport(testutil.ErrRoundTripper{}, &stubVPNSession{}, creds)

	req, err := http.NewRequestWithContext(
		dpaiDomain.WithUserID(context.Background(), "42"),
		http.MethodGet, "https://dpai.ahut.edu.cn/", nil)
	require.NoError(t, err)

	resp, err := tr.RoundTrip(req)
	if resp != nil {
		_ = resp.Body.Close()
	}
	require.Error(t, err)
	assert.Contains(t, err.Error(), "智慧校园未绑定")
}
