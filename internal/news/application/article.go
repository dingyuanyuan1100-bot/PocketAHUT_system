package application

import (
	"context"
	"fmt"
	"net/url"

	newsdomain "github.com/domye/campus/internal/news/domain"
	"github.com/domye/campus/internal/news/infrastructure/parser"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/password"
	"github.com/domye/campus/pkg/timeutil"
)

// ---------- 文章正文 ----------

// GetArticleContent 获取文章正文，缓存区分 VPN 和直连来源
// userID 为空或未绑定 VPN 时走直连；已绑定 VPN 的 jwc 文章走 VPN 代理
func (s *Service) GetArticleContent(ctx context.Context, articleURL string, userID string) (*ArticleContent, error) {
	parsedArticleURL, parseErr := newsdomain.ParseAllowedArticleURL(articleURL)
	if parseErr != nil {
		return nil, parseErr
	}
	articleURL = parsedArticleURL.String()
	viaVPN := s.vpnClient != nil && parsedArticleURL.Hostname() == "jwc.ahut.edu.cn" && parsedArticleURL.Path == "/new-article.jsp" && userID != ""

	urlHash := password.MD5Hash(articleURL)

	var cached newsdomain.ArticleContent
	if err := s.cacheRepo.GetArticle(ctx, urlHash, viaVPN, &cached); err == nil && cached.Title != "" {
		return &cached, nil
	}

	var content *ArticleContent
	var err error

	if viaVPN {
		content, err = s.getArticleViaVPN(ctx, articleURL, userID)
		if err != nil {
			// VPN 失败时按直连重试，但直连结果不覆盖 VPN 缓存
			logger.SysLog(fmt.Sprintf("[News] VPN 获取文章失败，回退到直连: %v", err))
			content, err = s.getArticleDirect(ctx, articleURL)
			if err != nil {
				return nil, err
			}
			return content, nil
		}
	} else {
		content, err = s.getArticleDirect(ctx, articleURL)
		if err != nil {
			return nil, err
		}
	}

	if err := s.cacheRepo.SetArticle(ctx, urlHash, viaVPN, content, articleCacheTTL+timeutil.AddRandomTimeShift(-articleCacheJitter, articleCacheJitter)); err != nil {
		logger.SysError("写入文章内容缓存失败: " + err.Error())
	}
	return content, nil
}

// getArticleDirect 通过直连获取文章内容
func (s *Service) getArticleDirect(ctx context.Context, articleURL string) (*ArticleContent, error) {
	resp, err := s.client.R().SetContext(ctx).Get(articleURL)
	if err != nil {
		return nil, fmt.Errorf("获取文章失败: %w", err)
	}
	return parser.ParseArticleContent(resp.Body(), articleURL)
}

// getArticleViaVPN 通过 VPN 代理获取 jwc 文章内容，图片转为 base64 内嵌
func (s *Service) getArticleViaVPN(ctx context.Context, articleURL string, userID string) (*ArticleContent, error) {
	u, err := url.Parse(articleURL)
	if err != nil {
		return nil, fmt.Errorf("解析文章URL失败: %w", err)
	}
	internalPath := u.Path
	if u.RawQuery != "" {
		internalPath += "?" + u.RawQuery
	}

	body, err := s.vpnClient.ProxyRequest(ctx, "jwc", userID, "GET", internalPath, nil, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("通过智慧校园获取文章失败: %w", err)
	}

	content, err := parser.ParseArticleContent(body, articleURL)
	if err != nil {
		return nil, err
	}

	// 将正文中 VPN 内网图片转为 base64 内嵌，前端无需 VPN 即可显示
	content.Content, err = parser.ConvertVpnImagesToBase64(ctx, content.Content, func(ctx context.Context, imgURL string) ([]byte, error) {
		return s.vpnClient.DownloadFile(ctx, imgURL, userID)
	})
	if err != nil {
		logger.SysLog(fmt.Sprintf("[News] 部分图片转 base64 失败: %v", err))
	}
	return content, nil
}
