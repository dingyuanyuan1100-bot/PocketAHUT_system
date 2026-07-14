package application

import (
	"context"
	"encoding/base64"
	"fmt"
	"regexp"
	"strings"

	"github.com/domye/campus/common"
	"github.com/domye/campus/pkg/password"
	newsdomain "github.com/domye/campus/internal/news/domain"
	"github.com/domye/campus/internal/news/infrastructure/parser"
	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
)

// ---------- 文章正文 ----------

// GetArticleContent 获取文章正文，缓存区分 VPN 和直连来源
// userID 为空或未绑定 VPN 时走直连；已绑定 VPN 的 jwc 文章走 VPN 代理
func (s *Service) GetArticleContent(ctx context.Context, articleURL string, userID string) (*ArticleContent, error) {
	viaVPN := s.vpnClient != nil && strings.Contains(articleURL, "jwc.ahut.edu.cn/new-article.jsp") && userID != ""

	urlHash := password.MD5Hash(articleURL)

	var cached newsdomain.ArticleContent
	if err := s.cacheRepo.GetArticle(ctx, urlHash, viaVPN, &cached); err == nil && cached.Title != "" {
		return newsdomain.ConvertArticleContent(&cached), nil
	}

	var content *ArticleContent
	var err error

	if viaVPN {
		content, err = s.getArticleViaVPN(ctx, articleURL, userID)
		if err != nil {
			// VPN 失败时按直连重试，但直连结果不覆盖 VPN 缓存
			common.SysLog(fmt.Sprintf("[News] VPN 获取文章失败，回退到直连: %v", err))
			content, err = s.getArticleDirect(articleURL)
			if err != nil {
				return nil, err
			}
			return content, nil
		}
	} else {
		content, err = s.getArticleDirect(articleURL)
		if err != nil {
			return nil, err
		}
	}

	oldContent := newsdomain.ToOldArticleContent(content)
	_ = s.cacheRepo.SetArticle(ctx, urlHash, viaVPN, oldContent, articleCacheTTL+infrastructure.AddRandomTimeShift(-articleCacheJitter, articleCacheJitter))
	return content, nil
}

// getArticleDirect 通过直连获取文章内容
func (s *Service) getArticleDirect(articleURL string) (*ArticleContent, error) {
	resp, err := s.client.R().Get(articleURL)
	if err != nil {
		return nil, fmt.Errorf("获取文章失败: %w", err)
	}
	oldContent, err := parser.ParseArticleContent(resp.String(), articleURL)
	if err != nil {
		return nil, err
	}
	return newsdomain.ConvertArticleContent(oldContent), nil
}

// getArticleViaVPN 通过 VPN 代理获取 jwc 文章内容，图片转为 base64 内嵌
func (s *Service) getArticleViaVPN(ctx context.Context, articleURL string, userID string) (*ArticleContent, error) {
	internalPath := strings.TrimPrefix(articleURL, "https://jwc.ahut.edu.cn")
	if internalPath == articleURL {
		internalPath = strings.TrimPrefix(articleURL, "http://jwc.ahut.edu.cn")
	}
	if !strings.HasPrefix(internalPath, "/") {
		internalPath = "/" + internalPath
	}

	body, err := s.vpnClient.ProxyRequest(ctx, "jwc", userID, "GET", internalPath, nil, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("通过 VPN 获取文章失败: %w", err)
	}

	oldContent, err := parser.ParseArticleContent(string(body), articleURL)
	if err != nil {
		return nil, err
	}

	content := newsdomain.ConvertArticleContent(oldContent)

	// 将正文中 VPN 内网图片转为 base64 内嵌，前端无需 VPN 即可显示
	content.Content, err = s.convertVpnImagesToBase64(ctx, content.Content, userID)
	if err != nil {
		common.SysLog(fmt.Sprintf("[News] 部分图片转 base64 失败: %v", err))
	}
	return content, nil
}

// convertVpnImagesToBase64 将 HTML 中 VPN 代理路径的图片下载并转为 base64 内嵌
// 匹配特征：URL 中含 /{protocol}/{hash}/ 路径
func (s *Service) convertVpnImagesToBase64(ctx context.Context, html string, userID string) (string, error) {
	re := regexp.MustCompile(`<img\s[^>]*?src="(https?://[^"]*?/https/[^"'?]+(?:\?[^"']*)?)"[^>]*?>`)
	matches := re.FindAllStringSubmatch(html, -1)
	if len(matches) == 0 {
		return html, nil
	}

	for _, m := range matches {
		fullTag := m[0]
		imgURL := m[1]

		// 统一 domain 为 vpncas
		imgURL = strings.Replace(imgURL, "https://jwc.ahut.edu.cn/", "https://vpncas.ahut.edu.cn/", 1)
		imgURL = strings.Replace(imgURL, "http://jwc.ahut.edu.cn/", "https://vpncas.ahut.edu.cn/", 1)

		// 去掉 ?vpn- 追踪参数
		if idx := strings.Index(imgURL, "?vpn-"); idx > 0 {
			imgURL = imgURL[:idx]
		}

		imgData, err := s.vpnClient.DownloadFile(ctx, imgURL, userID)
		if err != nil {
			common.SysLog(fmt.Sprintf("[News] 图片下载失败 %s: %v", imgURL, err))
			continue
		}

		// 验证响应确实是图片（非 login page HTML）
		if len(imgData) == 0 || imgData[0] == '<' {
			common.SysLog(fmt.Sprintf("[News] 图片下载返回非图片内容，跳过: %s", imgURL))
			continue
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

		html = strings.Replace(html, fullTag, strings.Replace(fullTag, m[1], dataURI, 1), 1)
	}

	return html, nil
}
