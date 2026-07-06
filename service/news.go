package service

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	"github.com/domye/campus/types"
	"github.com/go-resty/resty/v2"
)

const (
	jwcBaseURL    = "https://jwc.ahut.edu.cn"
	newsBaseURL   = "https://news.ahut.edu.cn"
	academicURL   = jwcBaseURL + "/index/xytz.htm"
	announceURL   = jwcBaseURL + "/index/fftz.htm"
	schoolNewsURL = newsBaseURL + "/xyyw.htm"
)

// NewsType 新闻类别
type NewsType string

const (
	NewsAcademic     NewsType = "academic"     // 学业通知
	NewsAnnouncement NewsType = "announcement" // 公告通知
	NewsSchool       NewsType = "school"       // 学校要闻
)

// 缓存 TTL
const (
	newsListCacheTTL    = 10 * time.Minute
	articleCacheTTL     = 30 * time.Minute
	articleCacheJitter  = 5 * time.Minute
)

// NewsService 新闻服务
type NewsService struct {
	client    *resty.Client
	vpnClient *VpnCasService
}

func NewNewsService() *NewsService {
	client := resty.New().
		SetTimeout(15 * time.Second).
		SetHeaders(map[string]string{
			"User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		})

	if proxyURL := config.ClientHTTPProxy(); proxyURL != "" {
		client.SetProxy(proxyURL)
	}

	return &NewsService{client: client}
}

// SetVpnClient 设置 VPN 服务，启用 VPN 代理访问
func (s *NewsService) SetVpnClient(v *VpnCasService) {
	s.vpnClient = v
}

// ---------- 新闻列表 ----------

// GetNews 获取指定类别的新闻列表（含缓存）
func (s *NewsService) GetNews(ctx context.Context, newsType NewsType) ([]types.NewsItem, error) {
	cacheKey := common.CacheKeyNewsList(string(newsType))
	var cached []types.NewsItem
	if err := common.RedisGetJSON(ctx, cacheKey, &cached); err == nil && cached != nil {
		return cached, nil
	}

	news, err := s.fetchNews(newsType)
	if err != nil {
		return nil, err
	}

	_ = common.RedisSetJSON(ctx, cacheKey, news, newsListCacheTTL+common.AddRandomTimeShift(-2*time.Minute, 2*time.Minute))
	return news, nil
}

// fetchNews 从学校网站获取新闻列表（无缓存）
func (s *NewsService) fetchNews(newsType NewsType) ([]types.NewsItem, error) {
	var url string
	var parseFn func(html string) ([]types.NewsItem, error)

	switch newsType {
	case NewsAcademic:
		url = academicURL
		parseFn = func(html string) ([]types.NewsItem, error) {
			return common.ParseAcademicNotifications(html, jwcBaseURL)
		}
	case NewsAnnouncement:
		url = announceURL
		parseFn = func(html string) ([]types.NewsItem, error) {
			return common.ParseAcademicNotifications(html, jwcBaseURL)
		}
	case NewsSchool:
		url = schoolNewsURL
		parseFn = func(html string) ([]types.NewsItem, error) {
			return common.ParseSchoolNews(html, newsBaseURL)
		}
	default:
		return nil, fmt.Errorf("不支持的新闻类别: %s", newsType)
	}

	resp, err := s.client.R().Get(url)
	if err != nil {
		return nil, fmt.Errorf("获取新闻失败: %w", err)
	}

	return parseFn(resp.String())
}

// GetAllNews 获取全部类别新闻，按时间降序排列
func (s *NewsService) GetAllNews(ctx context.Context) ([]types.NewsItem, error) {
	cats := []NewsType{NewsAcademic, NewsAnnouncement, NewsSchool}

	all := make([]types.NewsItem, 0)
	var errs []error
	for _, cat := range cats {
		news, err := s.GetNews(ctx, cat)
		if err != nil {
			errs = append(errs, fmt.Errorf("获取%s新闻失败: %w", cat, err))
			continue
		}
		all = append(all, news...)
	}

	if len(all) == 0 && len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	sort.Slice(all, func(i, j int) bool {
		return all[i].Date > all[j].Date
	})

	return all, nil
}

// ---------- 文章正文 ----------

// GetArticleContent 获取文章正文，缓存区分 VPN 和直连来源
// userID 为空或未绑定 VPN 时走直连；已绑定 VPN 的 jwc 文章走 VPN 代理
func (s *NewsService) GetArticleContent(ctx context.Context, articleURL string, userID string) (*types.ArticleContent, error) {
	viaVPN := s.vpnClient != nil && strings.Contains(articleURL, "jwc.ahut.edu.cn/new-article.jsp") && userID != ""

	urlHash := md5Hash(articleURL)
	cacheKey := common.CacheKeyNewsArticle(urlHash, viaVPN)

	var cached types.ArticleContent
	if err := common.RedisGetJSON(ctx, cacheKey, &cached); err == nil && cached.Title != "" {
		return &cached, nil
	}

	var content *types.ArticleContent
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

	_ = common.RedisSetJSON(ctx, cacheKey, content, articleCacheTTL+common.AddRandomTimeShift(-articleCacheJitter, articleCacheJitter))
	return content, nil
}

// getArticleDirect 通过直连获取文章内容
func (s *NewsService) getArticleDirect(articleURL string) (*types.ArticleContent, error) {
	resp, err := s.client.R().Get(articleURL)
	if err != nil {
		return nil, fmt.Errorf("获取文章失败: %w", err)
	}
	return common.ParseArticleContent(resp.String(), articleURL)
}

// getArticleViaVPN 通过 VPN 代理获取 jwc 文章内容，图片转为 base64 内嵌
func (s *NewsService) getArticleViaVPN(ctx context.Context, articleURL string, userID string) (*types.ArticleContent, error) {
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

	content, err := common.ParseArticleContent(string(body), articleURL)
	if err != nil {
		return nil, err
	}

	// 将正文中 VPN 内网图片转为 base64 内嵌，前端无需 VPN 即可显示
	content.Content, err = s.convertVpnImagesToBase64(ctx, content.Content, userID)
	if err != nil {
		common.SysLog(fmt.Sprintf("[News] 部分图片转 base64 失败: %v", err))
	}
	return content, nil
}

// convertVpnImagesToBase64 将 HTML 中 VPN 代理路径的图片下载并转为 base64 内嵌
// 匹配特征：URL 中含 /{protocol}/{hash}/ 路径
func (s *NewsService) convertVpnImagesToBase64(ctx context.Context, html string, userID string) (string, error) {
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

// ---------- 工具函数 ----------

func md5Hash(s string) string {
	h := md5.Sum([]byte(s))
	return hex.EncodeToString(h[:])
}
