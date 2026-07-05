package common

import (
	"net"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGetTimeStringUsesUTCSecondPrefixAndNumericSuffix(t *testing.T) {
	before := time.Now().UTC().Add(-1 * time.Second)
	value := GetTimeString()
	after := time.Now().UTC().Add(1 * time.Second)

	require.Regexp(t, regexp.MustCompile(`^\d{15,23}$`), value)

	prefix := value[:14]
	parsed, err := time.Parse("20060102150405", prefix)
	require.NoError(t, err)
	require.False(t, parsed.Before(before), "timestamp prefix should not be before test start")
	require.False(t, parsed.After(after), "timestamp prefix should not be after test end")
}

func TestIsRunningInContainerDetectsContainerEnvironmentVariable(t *testing.T) {
	t.Setenv("container", "docker")

	require.True(t, IsRunningInContainer())
}

func TestIsSpecialOrPrivateIPv4RecognizesPrivateAndReservedRanges(t *testing.T) {
	tests := []struct {
		name string
		a    int
		b    int
		c    int
		want bool
	}{
		{name: "zero range", a: 0, b: 1, c: 2, want: true},
		{name: "private 10", a: 10, b: 1, c: 2, want: true},
		{name: "loopback", a: 127, b: 0, c: 0, want: true},
		{name: "cgnat lower", a: 100, b: 64, c: 0, want: true},
		{name: "cgnat upper", a: 100, b: 127, c: 255, want: true},
		{name: "link local", a: 169, b: 254, c: 0, want: true},
		{name: "private 172 lower", a: 172, b: 16, c: 0, want: true},
		{name: "private 172 upper", a: 172, b: 31, c: 255, want: true},
		{name: "private 192", a: 192, b: 168, c: 1, want: true},
		{name: "benchmark range", a: 198, b: 19, c: 1, want: true},
		{name: "test net 203", a: 203, b: 0, c: 113, want: true},
		{name: "multicast", a: 224, b: 0, c: 0, want: true},
		{name: "public google dns", a: 8, b: 8, c: 8, want: false},
		{name: "public cloudflare dns", a: 1, b: 1, c: 1, want: false},
		{name: "public 172 outside private", a: 172, b: 32, c: 0, want: false},
		{name: "public 100 outside cgnat", a: 100, b: 128, c: 0, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, isSpecialOrPrivateIPv4(tt.a, tt.b, tt.c))
		})
	}
}

func TestRandomIPAddrV4GeneratesPublicIPv4Addresses(t *testing.T) {
	for range 100 {
		value := RandomIPAddrV4()
		ip := net.ParseIP(value)
		require.NotNil(t, ip, "generated value should parse as IP: %s", value)
		require.NotNil(t, ip.To4(), "generated value should be IPv4: %s", value)

		octets := ip.To4()
		require.False(t, isSpecialOrPrivateIPv4(int(octets[0]), int(octets[1]), int(octets[2])), value)
	}
}
