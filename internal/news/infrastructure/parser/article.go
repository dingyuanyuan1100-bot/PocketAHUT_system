package parser

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/pkg/logger"
)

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

		// 统一 domain 为 vpncas
		imgURL = strings.Replace(imgURL, "https://jwc.ahut.edu.cn/", "https://vpncas.ahut.edu.cn/", 1)
		imgURL = strings.Replace(imgURL, "http://jwc.ahut.edu.cn/", "https://vpncas.ahut.edu.cn/", 1)

		// 去掉 ?vpn- 追踪参数
		if idx := strings.Index(imgURL, "?vpn-"); idx > 0 {
			imgURL = imgURL[:idx]
		}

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

		mime := "image/png"
		u := strings.ToLower(imgURL)
		if strings.Contains(u, ".jpg") || strings.Contains(u, ".jpeg") {
			mime = "image/jpeg"
		} else if strings.Contains(u, ".gif") {
			mime = "image/gif"
		} else if strings.Contains(u, ".webp") {
			mime = "image/webp"
		}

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
