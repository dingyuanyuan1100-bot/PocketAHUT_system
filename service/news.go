package service

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	"github.com/domye/campus/model"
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
func (s *NewsService) GetNews(newsType NewsType) ([]types.NewsItem, error) {
	cacheKey := common.CacheKeyNewsList(string(newsType))
	var cached []types.NewsItem
	if err := common.RedisGetJSON(context.Background(), cacheKey, &cached); err == nil && cached != nil {
		return cached, nil
	}

	news, err := s.fetchNews(newsType)
	if err != nil {
		return nil, err
	}

	_ = common.RedisSetJSON(context.Background(), cacheKey, news, newsListCacheTTL+common.AddRandomTimeShift(-2*time.Minute, 2*time.Minute))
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
func (s *NewsService) GetAllNews() ([]types.NewsItem, error) {
	cats := []NewsType{NewsAcademic, NewsAnnouncement, NewsSchool}

	all := make([]types.NewsItem, 0)
	var errs []error
	for _, cat := range cats {
		news, err := s.GetNews(cat)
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
func (s *NewsService) GetArticleContent(articleURL string, userID string) (*types.ArticleContent, error) {
	viaVPN := s.vpnClient != nil && strings.Contains(articleURL, "jwc.ahut.edu.cn/new-article.jsp") && userID != ""

	urlHash := md5Hash(articleURL)
	cacheKey := common.CacheKeyNewsArticle(urlHash, viaVPN)

	var cached types.ArticleContent
	if err := common.RedisGetJSON(context.Background(), cacheKey, &cached); err == nil && cached.Title != "" {
		return &cached, nil
	}

	var content *types.ArticleContent
	var err error

	if viaVPN {
		content, err = s.getArticleViaVPN(articleURL, userID)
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

	_ = common.RedisSetJSON(context.Background(), cacheKey, content, articleCacheTTL+common.AddRandomTimeShift(-articleCacheJitter, articleCacheJitter))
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

// getArticleViaVPN 通过 VPN 代理获取 jwc 文章内容
func (s *NewsService) getArticleViaVPN(articleURL string, userID string) (*types.ArticleContent, error) {
	internalPath := strings.TrimPrefix(articleURL, "https://jwc.ahut.edu.cn")
	if internalPath == articleURL {
		internalPath = strings.TrimPrefix(articleURL, "http://jwc.ahut.edu.cn")
	}
	if !strings.HasPrefix(internalPath, "/") {
		internalPath = "/" + internalPath
	}

	sysUser, err := model.GetSysUserByUserID(context.Background(), userID, common.VpnCasSysCode)
	if err != nil {
		return nil, fmt.Errorf("未绑定 VPN 账号")
	}

	body, err := s.vpnClient.ProxyRequest(context.Background(), "jwc", sysUser.Username, sysUser.Password, "GET", internalPath, nil, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("通过 VPN 获取文章失败: %w", err)
	}

	return common.ParseArticleContent(string(body), articleURL)
}

// ---------- 工具函数 ----------

func md5Hash(s string) string {
	h := md5.Sum([]byte(s))
	return hex.EncodeToString(h[:])
}
