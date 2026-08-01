package application

import (
	"testing"

	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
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
	u1 := buildJwxtVPNURL(vpncasDomain.LoginToXkPath, nil)
	wantPrefix := "https://vpncas.ahut.edu.cn/http/" + vpncasDomain.VpnHashMapping["jwxt"].Hash + "/jsxsd/xk/LoginToXk"
	if u1 != wantPrefix {
		t.Errorf("buildJwxtVPNURL(LoginToXkPath) = %q, want %q", u1, wantPrefix)
	}

	// 无 /jsxsd 前缀应自动补充
	u2 := buildJwxtVPNURL("/kscj/cjcx_list", map[string]string{"kksj": "2026-2027-1"})
	if len(u2) <= len(wantPrefix) || u2[:len("https://vpncas.ahut.edu.cn/http/"+vpncasDomain.VpnHashMapping["jwxt"].Hash+"/jsxsd/kscj/cjcx_list")] != "https://vpncas.ahut.edu.cn/http/"+vpncasDomain.VpnHashMapping["jwxt"].Hash+"/jsxsd/kscj/cjcx_list" {
		t.Errorf("buildJwxtVPNURL 自动补 /jsxsd 失败: %q", u2)
	}
}
