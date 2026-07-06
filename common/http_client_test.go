package common

import (
	"net"
	"testing"

	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/require"
)

func TestInjectForgedIpHeadersSetsConsistentPublicIPv4(t *testing.T) {
	client := resty.New()
	req := client.R()

	err := InjectForgedIpHeaders(client, req)

	require.NoError(t, err)
	forwardedFor := req.Header.Get("X-Forwarded-For")
	require.NotEmpty(t, forwardedFor)
	require.Equal(t, forwardedFor, req.Header.Get("X-Real-IP"))
	require.Equal(t, forwardedFor, req.Header.Get("Remote-Addr"))

	ip := net.ParseIP(forwardedFor)
	require.NotNil(t, ip)
	require.NotNil(t, ip.To4())

	octets := ip.To4()
	require.False(t, isSpecialOrPrivateIPv4(int(octets[0]), int(octets[1]), int(octets[2])))
}
