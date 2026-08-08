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
			if got := vpncasApp.IsJwxtSessionExpired([]byte(tt.body)); got != tt.want {
				t.Errorf("IsJwxtSessionExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBuildJwxtVPNURLPreservesParams(t *testing.T) {
	u := vpncasDomain.BuildJwxtURL("/kscj/cjcx_list", map[string]string{"kksj": "2026-2027-1", "kcxz": ""})
	want := "https://vpncas.ahut.edu.cn/http/" + vpncasDomain.VpnHashMapping["jwxt"].Hash + "/jsxsd/kscj/cjcx_list?kcxz=&kksj=2026-2027-1"
	if u != want {
		t.Errorf("BuildJwxtURL() = %q, want %q", u, want)
	}
}

// TestBuildJwxtURLFourInputs BuildJwxtURL 路径拼接回归：四类输入均必须拼出正确 URL。
func TestBuildJwxtURLFourInputs(t *testing.T) {
	hash := vpncasDomain.VpnHashMapping["jwxt"].Hash
	prefix := "https://vpncas.ahut.edu.cn/http/" + hash
	tests := []struct {
		name string
		path string
		want string
	}{
		{
			name: "无前导斜杠 .do",
			path: "dzqd/cjpmzmdy.do",
			want: prefix + "/jsxsd/dzqd/cjpmzmdy.do",
		},
		{
			name: "无前导斜杠 list.do",
			path: "xskb/xskb_list.do",
			want: prefix + "/jsxsd/xskb/xskb_list.do",
		},
		{
			name: "带前导斜杠无 jsxsd",
			path: "/kscj/cjcx_list",
			want: prefix + "/jsxsd/kscj/cjcx_list",
		},
		{
			name: "已含 /jsxsd 前缀不重复",
			path: "/jsxsd/xk/LoginToXk",
			want: prefix + "/jsxsd/xk/LoginToXk",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := vpncasDomain.BuildJwxtURL(tt.path, nil)
			if got != tt.want {
				t.Errorf("BuildJwxtURL(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}
