package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseAllowedArticleURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		raw     string
		wantErr bool
	}{
		{name: "jwc", raw: "https://jwc.ahut.edu.cn/info/1001/10001.htm"},
		{name: "news", raw: "https://news.ahut.edu.cn/info/1001/10001.htm"},
		{name: "explicit https port", raw: "https://news.ahut.edu.cn:443/info/1.htm"},
		{name: "http rejected", raw: "http://news.ahut.edu.cn/info/1.htm", wantErr: true},
		{name: "loopback rejected", raw: "http://127.0.0.1:8080/internal", wantErr: true},
		{name: "localhost rejected", raw: "https://localhost/internal", wantErr: true},
		{name: "private ip rejected", raw: "https://10.0.0.1/internal", wantErr: true},
		{name: "suffix confusion rejected", raw: "https://news.ahut.edu.cn.attacker.example/x", wantErr: true},
		{name: "userinfo confusion rejected", raw: "https://news.ahut.edu.cn@attacker.example/x", wantErr: true},
		{name: "nonstandard port rejected", raw: "https://news.ahut.edu.cn:8443/x", wantErr: true},
		{name: "empty rejected", raw: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseAllowedArticleURL(tt.raw)
			if tt.wantErr {
				require.Error(t, err)
				require.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, got)
		})
	}
}
