package application

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/logger"

	newsdomain "github.com/domye/campus/internal/news/domain"
	"github.com/domye/campus/internal/news/infrastructure/parser"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/pkg/randutil"
	newsCache "github.com/domye/campus/storage/redis/news"
	"github.com/go-resty/resty/v2"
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
	vpnClient vpncasApp.VpnProxyService // nil 表示不禁用 VPN
	cacheRepo newsCache.NewsCacheRepoInterface
}

// NewService 创建新闻服务
func NewService(cacheRepo newsCache.NewsCacheRepoInterface, proxyURL string, vpnSvc vpncasApp.VpnProxyService) *Service {
	client := resty.New().
		SetTimeout(15 * time.Second).
		SetHeaders(map[string]string{
			"User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		})
	httputil.SetProxyFromEnv(client, proxyURL)
	return &Service{client: client, cacheRepo: cacheRepo, vpnClient: vpnSvc}
}

// ---------- 新闻列表 ----------

// GetNews 获取指定类别的新闻列表（含缓存）
func (s *Service) GetNews(ctx context.Context, newsType NewsType) ([]NewsItem, error) {
	var cached []newsdomain.NewsItem
	if err := s.cacheRepo.GetList(ctx, string(newsType), &cached); err == nil && cached != nil {
		return cached, nil
	}

	items, err := s.fetchNews(newsType)
	if err != nil {
		return nil, err
	}

	if err := s.cacheRepo.SetList(ctx, string(newsType), items, newsListCacheTTL+randutil.AddRandomTimeShift(-2*time.Minute, 2*time.Minute)); err != nil {
		logger.SysError("写入新闻列表缓存失败: " + err.Error())
	}
	return items, nil
}

// fetchNews 从学校网站获取新闻列表（无缓存）
func (s *Service) fetchNews(newsType NewsType) ([]NewsItem, error) {
	var url string
	switch newsType {
	case NewsAcademic:
		url = academicURL
	case NewsAnnouncement:
		url = announceURL
	case NewsSchool:
		url = schoolNewsURL
	default:
		return nil, fmt.Errorf("不支持的新闻类别: %s", newsType)
	}

	resp, err := s.client.R().Get(url)
	if err != nil {
		return nil, fmt.Errorf("获取新闻失败: %w", err)
	}

	switch newsType {
	case NewsAcademic, NewsAnnouncement:
		return parser.ParseAcademicNotifications(resp.Body(), jwcBaseURL)
	case NewsSchool:
		return parser.ParseSchoolNews(resp.Body(), newsBaseURL)
	default:
		return nil, fmt.Errorf("不支持的新闻类别: %s", newsType)
	}
}

// GetAllNews 获取全部类别新闻，按时间降序排列
func (s *Service) GetAllNews(ctx context.Context) ([]NewsItem, error) {
	cats := []struct {
		typ  NewsType
		name string
	}{
		{NewsAcademic, "学业通知"},
		{NewsAnnouncement, "公告通知"},
		{NewsSchool, "学校要闻"},
	}

	type result struct {
		items []NewsItem
		err   error
	}
	results := make([]result, len(cats))

	var wg sync.WaitGroup
	for i, cat := range cats {
		wg.Add(1)
		gopool.Go(func() {
			defer wg.Done()
			items, err := s.GetNews(ctx, cat.typ)
			results[i] = result{items, err}
		})
	}
	wg.Wait()

	all := make([]NewsItem, 0)
	var errs []error
	for i, cat := range cats {
		r := results[i]
		if r.err != nil {
			errs = append(errs, fmt.Errorf("获取%s新闻失败: %w", cat.name, r.err))
			continue
		}
		all = append(all, r.items...)
	}

	if len(errs) > 0 {
		logger.SysError("GetAllNews 部分类别失败: " + errors.Join(errs...).Error())
	}
	if len(all) == 0 && len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	sort.Slice(all, func(i, j int) bool {
		return all[i].Date > all[j].Date
	})
	return all, nil
}
