package domain_test

import (
	"strings"
	"testing"

	vpncasdomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/stretchr/testify/require"
)

func TestVpnHashRoundTrip(t *testing.T) {
	domains := []string{
		"jwxt.ahut.edu.cn",
		"portal.example.edu.cn",
		"a",
	}

	for _, domain := range domains {
		t.Run(domain, func(t *testing.T) {
			hash := vpncasdomain.DomainToVpnHash(domain)
			require.NotEmpty(t, hash)
			require.True(t, strings.HasPrefix(hash, "77726476706e69737468656265737421"))

			got, err := vpncasdomain.VpnHashToDomain(hash)
			require.NoError(t, err)
			require.Equal(t, domain, got)
			require.Equal(t, domain, vpncasdomain.MustVpnHashToDomain(hash))
		})
	}
}

func TestVpnHashToDomainRejectsInvalidHash(t *testing.T) {
	domain, err := vpncasdomain.VpnHashToDomain("short")
	require.Error(t, err)
	require.Empty(t, domain)
	require.Equal(t, "short", vpncasdomain.MustVpnHashToDomain("short"))

	invalidHex := strings.Repeat("0", 32) + "zz"
	domain, err = vpncasdomain.VpnHashToDomain(invalidHex)
	require.Error(t, err)
	require.Empty(t, domain)
	require.Equal(t, invalidHex, vpncasdomain.MustVpnHashToDomain(invalidHex))
}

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

// TestDomainToVpnHashCached 验证 hash 缓存返回稳定结果（同域名多次调用一致）
func TestDomainToVpnHashCached(t *testing.T) {
	domain := "jwxt.ahut.edu.cn"
	h1 := vpncasdomain.DomainToVpnHash(domain)
	h2 := vpncasdomain.DomainToVpnHash(domain)
	h3 := vpncasdomain.DomainToVpnHash(domain)
	require.Equal(t, h1, h2)
	require.Equal(t, h2, h3)

	// 缓存结果必须仍可正确解码回域名（兼容原算法）
	got, err := vpncasdomain.VpnHashToDomain(h1)
	require.NoError(t, err)
	require.Equal(t, domain, got)
}
