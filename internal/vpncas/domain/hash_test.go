package domain_test

import (
	"testing"

	vpncasdomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/stretchr/testify/require"
)

func TestBuildVpnURLAddsPathSlash(t *testing.T) {
	domain := "jwxt.ahut.edu.cn"
	hash := vpncasdomain.DomainToVpnHash(domain)

	require.Equal(t,
		"https://vpncas.ahut.edu.cn/http/"+hash+"/portal/login",
		vpncasdomain.BuildVpnURL(domain, "portal/login", "http"),
	)
	require.Equal(t,
		"https://vpncas.ahut.edu.cn/https/"+hash+"/portal/login",
		vpncasdomain.BuildVpnURL(domain, "/portal/login", "https"),
	)
}

// TestEncodeKV EncodeKV 编码边界：空 map 返回空串，非空按键排序且转义特殊字符。
func TestEncodeKV(t *testing.T) {
	require.Equal(t, "", vpncasdomain.EncodeKV(nil))
	require.Equal(t, "", vpncasdomain.EncodeKV(map[string]string{}))
	require.Equal(t, "a=1&b=2", vpncasdomain.EncodeKV(map[string]string{"b": "2", "a": "1"}))
	require.Equal(t, "k=%E5%A4%A7&v=x+y", vpncasdomain.EncodeKV(map[string]string{"v": "x y", "k": "大"}))
}

// TestDomainToVpnHashCached 验证 hash 缓存返回稳定结果（同域名多次调用一致）
func TestDomainToVpnHashCached(t *testing.T) {
	domain := "jwxt.ahut.edu.cn"
	h1 := vpncasdomain.DomainToVpnHash(domain)
	h2 := vpncasdomain.DomainToVpnHash(domain)
	h3 := vpncasdomain.DomainToVpnHash(domain)
	require.Equal(t, h1, h2)
	require.Equal(t, h2, h3)
}
