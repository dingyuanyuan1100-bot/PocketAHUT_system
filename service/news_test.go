package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMD5HashIsStable(t *testing.T) {
	require.Equal(t, "5d41402abc4b2a76b9719d911017c592", md5Hash("hello"))
	require.Equal(t, md5Hash("https://jwc.ahut.edu.cn/a.htm"), md5Hash("https://jwc.ahut.edu.cn/a.htm"))
	require.NotEqual(t, md5Hash("a"), md5Hash("b"))
}

func TestFetchNewsRejectsUnsupportedTypeBeforeNetworkRequest(t *testing.T) {
	svc := &NewsService{}

	items, err := svc.fetchNews(NewsType("unknown"))

	require.Nil(t, items)
	require.Error(t, err)
	require.ErrorContains(t, err, "unknown")
}

func TestSetVpnClientStoresClient(t *testing.T) {
	svc := &NewsService{}
	vpn := &VpnCasService{}

	svc.SetVpnClient(vpn)

	require.Same(t, vpn, svc.vpnClient)
}

func TestConvertVpnImagesToBase64ReturnsOriginalWhenNoVpnImage(t *testing.T) {
	svc := &NewsService{}
	html := `<article><p>content</p><img src="/static/logo.png"></article>`

	got, err := svc.convertVpnImagesToBase64(context.Background(), html, "user-42")

	require.NoError(t, err)
	require.Equal(t, html, got)
}
