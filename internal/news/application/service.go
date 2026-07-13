package application

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/domye/campus/pkg/httputil"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/internal/news/infrastructure/parser"
	newsCache "github.com/domye/campus/storage/redis/news"
	newsdomain "github.com/domye/campus/internal/news/domain"
	"github.com/go-resty/resty/v2"
	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
)

const (
	jwcBaseURL    = "https://jwc.ahut.edu.cn"
	newsBaseURL   = "https://news.ahut.edu.cn"
	academicURL   = jwcBaseURL + "/index/xytz.htm"
	announceURL   = jwcBaseURL + "/index/fftz.htm"
	schoolNewsURL = newsBaseURL + "/xyyw.htm"
)

// 缓存 TTL
const (
	newsListCacheTTL   = 10 * time.Minute
	articleCacheTTL    = 30 * time.Minute
	articleCacheJitter = 5 * time.Minute
)

// Service 新闻业务逻辑
type Service struct {
	client    *resty.Client
	vpnClient *vpncasApp.Service
	cacheRepo newsCache.NewsCacheRepoInterface
}

// NewService 创建新闻服务
func NewService(cacheRepo newsCache.NewsCacheRepoInterface, proxyURL string) *Service {
	client := resty.New().
		SetTimeout(15 * time.Second).
		SetHeaders(map[string]string{
			"User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		})
	httputil.SetProxyFromEnv(client, proxyURL)
	return &Service{client: client, cacheRepo: cacheRepo}
}

// SetVpnClient 设置 VPN 服务，启用 VPN 代理访问
func (s *Service) SetVpnClient(v *vpncasApp.Service) {
	s.vpnClient = v
}

// ---------- 新闻列表 ----------

// GetNews 获取指定类别的新闻列表（含缓存）
func (s *Service) GetNews(ctx context.Context, newsType NewsType) ([]NewsItem, error) {
	var cached []newsdomain.NewsItem
	if err := s.cacheRepo.GetList(ctx, string(newsType), &cached); err == nil && cached != nil {
		return newsdomain.ConvertNewsItems(cached), nil
	}

	items, err := s.fetchNews(newsType)
	if err != nil {
		return nil, err
	}

	// 转回 oldTypes 存入缓存
	oldItems := newsdomain.ToOldNewsItems(items)
	_ = s.cacheRepo.SetList(ctx, string(newsType), oldItems, newsListCacheTTL+infrastructure.AddRandomTimeShift(-2*time.Minute, 2*time.Minute))
	return items, nil
}

// fetchNews 从学校网站获取新闻列表（无缓存）
func (s *Service) fetchNews(newsType NewsType) ([]NewsItem, error) {
	var url string
	var parseFn func(html string) ([]newsdomain.NewsItem, error)

	switch newsType {
	case NewsAcademic:
		url = academicURL
		parseFn = func(html string) ([]newsdomain.NewsItem, error) {
			return parser.ParseAcademicNotifications(html, jwcBaseURL)
		}
	case NewsAnnouncement:
		url = announceURL
		parseFn = func(html string) ([]newsdomain.NewsItem, error) {
			return parser.ParseAcademicNotifications(html, jwcBaseURL)
		}
	case NewsSchool:
		url = schoolNewsURL
		parseFn = func(html string) ([]newsdomain.NewsItem, error) {
			return parser.ParseSchoolNews(html, newsBaseURL)
		}
	default:
		return nil, fmt.Errorf("不支持的新闻类别: %s", newsType)
	}

	resp, err := s.client.R().Get(url)
	if err != nil {
		return nil, fmt.Errorf("获取新闻失败: %w", err)
	}

	oldItems, err := parseFn(resp.String())
	if err != nil {
		return nil, err
	}
	return newsdomain.ConvertNewsItems(oldItems), nil
}

// GetAllNews 获取全部类别新闻，按时间降序排列
func (s *Service) GetAllNews(ctx context.Context) ([]NewsItem, error) {
	cats := []NewsType{NewsAcademic, NewsAnnouncement, NewsSchool}

	all := make([]NewsItem, 0)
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




