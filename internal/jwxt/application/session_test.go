package application

import (
	"testing"

	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
)

func TestClientIsSessionExpired(t *testing.T) {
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
			if got := clientIsSessionExpired([]byte(tt.body)); got != tt.want {
				t.Errorf("clientIsSessionExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}

// 直连 session 过期判定应与 vpncas 包下沉版本行为一致
func TestIsJwxtSessionExpiredConsistent(t *testing.T) {
	cases := []string{
		`<html><title>登录</title></html>`,
		`<script>window.location='LoginToXk'</script>`,
		`<html>请先登录系统</html>`,
		`<html><title>成绩查询</title></html>`,
		``,
	}
	for _, c := range cases {
		if got, want := clientIsSessionExpired([]byte(c)), vpncasApp.IsJwxtSessionExpired([]byte(c)); got != want {
			t.Errorf("case %q: clientIsSessionExpired=%v, vpncas IsJwxtSessionExpired=%v", c, got, want)
		}
	}
}

func TestEnsureLeadingSlash(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{in: "kscj/cjcx_list", want: "/kscj/cjcx_list"},
		{in: "/kscj/cjcx_list", want: "/kscj/cjcx_list"},
		{in: "", want: "/"},
	}
	for _, tt := range tests {
		if got := ensureLeadingSlash(tt.in); got != tt.want {
			t.Errorf("ensureLeadingSlash(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestBuildJwxtVPNURLPreservesParams(t *testing.T) {
	s := &Service{}
	u, err := s.buildJwxtVPNURL("/kscj/cjcx_list", map[string]string{"kksj": "2026-2027-1", "kcxz": ""})
	if err != nil {
		t.Fatalf("buildJwxtVPNURL err: %v", err)
	}
	want := "https://vpncas.ahut.edu.cn/http/" + vpncasDomain.VpnHashMapping["jwxt"].Hash + "/jsxsd/kscj/cjcx_list?kcxz=&kksj=2026-2027-1"
	if u != want {
		t.Errorf("buildJwxtVPNURL() = %q, want %q", u, want)
	}
}
