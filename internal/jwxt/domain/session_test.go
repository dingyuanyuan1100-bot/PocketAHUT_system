package domain

import "testing"

func TestIsJwxtSessionExpired(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{name: "登录页标题", body: `<html><title>登录</title></html>`, want: true},
		{name: "LoginToXk 重定向", body: `<script>window.location='LoginToXk'</script>`, want: true},
		{name: "请先登录系统", body: `<html>请先登录系统</html>`, want: true},
		{name: "已登录成绩页", body: `<html><title>成绩查询</title><table>...</table></html>`, want: false},
		{name: "空响应", body: ``, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsJwxtSessionExpired([]byte(tt.body)); got != tt.want {
				t.Errorf("IsJwxtSessionExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}
