package types

import (
	"strings"
	"testing"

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
			hash := DomainToVpnHash(domain)
			require.NotEmpty(t, hash)
			require.True(t, strings.HasPrefix(hash, vpnKeyHex))

			got, err := VpnHashToDomain(hash)
			require.NoError(t, err)
			require.Equal(t, domain, got)
			require.Equal(t, domain, MustVpnHashToDomain(hash))
		})
	}
}

func TestVpnHashToDomainRejectsInvalidHash(t *testing.T) {
	domain, err := VpnHashToDomain("short")
	require.Error(t, err)
	require.Empty(t, domain)
	require.Equal(t, "short", MustVpnHashToDomain("short"))

	invalidHex := strings.Repeat("0", len(vpnKeyHex)) + "zz"
	domain, err = VpnHashToDomain(invalidHex)
	require.Error(t, err)
	require.Empty(t, domain)
	require.Equal(t, invalidHex, MustVpnHashToDomain(invalidHex))
}

func TestBuildVpnURLAddsPathSlash(t *testing.T) {
	domain := "jwxt.ahut.edu.cn"
	hash := DomainToVpnHash(domain)

	require.Equal(t,
		"https://vpncas.ahut.edu.cn/http/"+hash+"/portal/login",
		BuildVpnURL(domain, "portal/login", "http"),
	)
	require.Equal(t,
		"https://vpncas.ahut.edu.cn/https/"+hash+"/portal/login",
		BuildVpnURL(domain, "/portal/login", "https"),
	)
}
