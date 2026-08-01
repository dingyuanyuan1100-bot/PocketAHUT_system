package application

import (
	"testing"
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
