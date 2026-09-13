package parser

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/pkg/logger"
)

// normalizeVpnImageURL 把 jwc 图片 URL 指向 vpncas 域，并去掉 ?vpn- 追踪参数。
func normalizeVpnImageURL(imgURL string) string {
	imgURL = strings.Replace(imgURL, "https://jwc.ahut.edu.cn/", "https://vpncas.ahut.edu.cn/", 1)
	imgURL = strings.Replace(imgURL, "http://jwc.ahut.edu.cn/", "https://vpncas.ahut.edu.cn/", 1)

	// 去掉 ?vpn- 追踪参数
	if idx := strings.Index(imgURL, "?vpn-"); idx > 0 {
		return imgURL[:idx]
	}
	return imgURL
}

// detectImageMime 按 URL 扩展名推断图片 MIME；无法识别时回退 image/png。
func detectImageMime(imgURL string) string {
	switch u := strings.ToLower(imgURL); {
	case strings.Contains(u, ".jpg") || strings.Contains(u, ".jpeg"):
		return "image/jpeg"
	case strings.Contains(u, ".gif"):
		return "image/gif"
	case strings.Contains(u, ".webp"):
		return "image/webp"
	default:
		return "image/png"
	}
}

// ConvertVpnImagesToBase64 将 HTML 中 VPN 代理路径的图片下载并转为 base64 内嵌。
func ConvertVpnImagesToBase64(ctx context.Context, html string, download func(ctx context.Context, imgURL string) ([]byte, error)) (string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return html, nil
	}

	replaced := false
	doc.Find("img[src]").Each(func(_ int, sel *goquery.Selection) {
		imgURL, ok := sel.Attr("src")
		if !ok || !strings.Contains(imgURL, "/https/") {
			return
		}

		imgURL = normalizeVpnImageURL(imgURL)

		imgData, err := download(ctx, imgURL)
		if err != nil {
			logger.SysLog(fmt.Sprintf("[News] 图片下载失败 %s: %v", imgURL, err))
			return
		}

		// 验证响应确实是图片（非 login page HTML）
		if len(imgData) == 0 || imgData[0] == '<' {
			logger.SysLog(fmt.Sprintf("[News] 图片下载返回非图片内容，跳过: %s", imgURL))
			return
		}

		mime := detectImageMime(imgURL)
		b64 := base64.StdEncoding.EncodeToString(imgData)
		dataURI := fmt.Sprintf("data:%s;base64,%s", mime, b64)

		sel.SetAttr("src", dataURI)
		replaced = true
	})

	if !replaced {
		return html, nil
	}
	out, err := doc.Html()
	if err != nil {
		return html, nil
	}
	return out, nil
}
