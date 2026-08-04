package application

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/pkg/logger"

	newsdomain "github.com/domye/campus/internal/news/domain"
	"github.com/domye/campus/internal/news/infrastructure/parser"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/pkg/randutil"
	newsCache "github.com/domye/campus/storage/redis/news"
	"github.com/go-resty/resty/v2"
	"golang.org/x/sync/singleflight"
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
	// fetchGroup 合并同类别并发缓存 miss，防止缓存击穿打爆上游。
	fetchGroup singleflight.Group
	// fetchNewsFn 可注入的抓取实现（默认走 resty），测试替换以统计调用次数。
	fetchNewsFn func(ctx context.Context, newsType NewsType) ([]NewsItem, error)
}

// NewService 创建新闻服务。
// newsClient 由 ClientFactory 注入（共享 transport 连接池），禁止自行创建 resty 实例。
func NewService(cacheRepo newsCache.NewsCacheRepoInterface, newsClient *resty.Client, vpnSvc vpncasApp.VpnProxyService) *Service {
	s := &Service{client: newsClient, cacheRepo: cacheRepo, vpnClient: vpnSvc}
	s.fetchNewsFn = s.fetchNews
	return s
}

// ---------- 新闻列表 ----------

// GetNews 获取指定类别的新闻列表（含缓存 + singleflight 防击穿）
// 支持并发调用：同类别并发缓存 miss 只触发一次上游抓取。
func (s *Service) GetNews(ctx context.Context, newsType NewsType) ([]NewsItem, error) {
	if !validNewsType(newsType) {
		return nil, fmt.Errorf("不支持的新闻类别: %s", newsType)
	}

	if cached, err := s.getCached(ctx, newsType); err == nil && cached != nil {
		return cached, nil
	}

	v, err, _ := s.fetchGroup.Do(string(newsType), func() (any, error) {
		// singleflight 只合并并发窗口；等待者可能已由其他请求写入缓存，二次检查避免重复抓取。
		if cached, err := s.getCached(ctx, newsType); err == nil && cached != nil {
			return cached, nil
		}

		items, err := s.fetchNewsFn(ctx, newsType)
		if err != nil {
			return nil, err
		}

		if err := s.cacheRepo.SetList(ctx, string(newsType), items, newsListCacheTTL+randutil.AddRandomTimeShift(-2*time.Minute, 2*time.Minute)); err != nil {
			logger.SysError("写入新闻列表缓存失败: " + err.Error())
		}
		return items, nil
	})
	if err != nil {
		return nil, err
	}
	return v.([]NewsItem), nil
}

// validNewsType 校验新闻类别是否受支持。
func validNewsType(t NewsType) bool {
	switch t {
	case NewsAcademic, NewsAnnouncement, NewsSchool:
		return true
	default:
		return false
	}
}

// getCached 读取类别新闻缓存，未命中返回 (nil, nil)。
func (s *Service) getCached(ctx context.Context, newsType NewsType) ([]NewsItem, error) {
	var cached []newsdomain.NewsItem
	if err := s.cacheRepo.GetList(ctx, string(newsType), &cached); err != nil {
		return nil, err
	}
	if cached == nil {
		return nil, nil
	}
	return cached, nil
}

// fetchNews 从学校网站获取新闻列表（无缓存）。
// 请求携带 ctx，支持调用方取消传播。
func (s *Service) fetchNews(ctx context.Context, newsType NewsType) ([]NewsItem, error) {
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

	resp, err := s.client.R().SetContext(ctx).Get(url)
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
