package parser

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConvertVpnImagesToBase64(t *testing.T) {
	download := func(ctx context.Context, imgURL string) ([]byte, error) {
		return []byte{0x89, 0x50, 0x4E, 0x47}, nil
	}
	html := `<html><body><p>正文段落</p><img src="https://jwc.ahut.edu.cn/https/abc/1.jpg?vpn-0=1"><img src="https://vpncas.ahut.edu.cn/https/abc/2.webp"><img src="https://other.com/x.png"></body></html>`

	out, err := ConvertVpnImagesToBase64(context.Background(), html, download)

	require.NoError(t, err)
	// VPN 图片被替换为 base64 data URI（mock 数据为 PNG 魔数 4 字节）
	require.Contains(t, out, "data:image/jpeg;base64,iVBORw==")
	require.Contains(t, out, "data:image/webp;base64,iVBORw==")
	// 非 VPN 图片保留原始地址
	require.Contains(t, out, `https://other.com/x.png`)
	// 正文保留
	require.Contains(t, out, "正文段落")
	// domain 已统一为 vpncas（jwc 前缀不再出现于 src）
	require.NotContains(t, out, `https://jwc.ahut.edu.cn/https/`)
}

func TestConvertVpnImagesToBase64SkipsNonImageResponse(t *testing.T) {
	// 响应以 '<' 开头（login page HTML），应跳过不替换
	download := func(ctx context.Context, imgURL string) ([]byte, error) {
		return []byte(`<html>login</html>`), nil
	}
	html := `<img src="https://jwc.ahut.edu.cn/https/abc/1.jpg">`

	out, err := ConvertVpnImagesToBase64(context.Background(), html, download)

	require.NoError(t, err)
	require.NotContains(t, out, "data:")
}

func TestConvertVpnImagesToBase64ReturnsOriginalWhenNoVpnImages(t *testing.T) {
	download := func(ctx context.Context, imgURL string) ([]byte, error) {
		return []byte{1}, nil
	}
	html := `<p>没有图片</p><img src="https://other.com/a.png">`

	out, err := ConvertVpnImagesToBase64(context.Background(), html, download)

	require.NoError(t, err)
	require.Equal(t, html, out)
}

func TestConvertVpnImagesToBase64SkipsDownloadError(t *testing.T) {
	download := func(ctx context.Context, imgURL string) ([]byte, error) {
		return nil, context.Canceled
	}
	html := `<img src="https://jwc.ahut.edu.cn/https/abc/1.jpg">`

	out, err := ConvertVpnImagesToBase64(context.Background(), html, download)

	require.NoError(t, err)
	require.NotContains(t, out, "data:")
}
