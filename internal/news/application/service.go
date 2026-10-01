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
	"github.com/domye/campus/pkg/timeutil"

	newsdomain "github.com/domye/campus/internal/news/domain"
	"github.com/domye/campus/internal/news/infrastructure/parser"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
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

// newsSource 新闻类别数据源描述：抓取 URL 与解析函数。
type newsSource struct {
	name    string
	url     string
	baseURL string
	parse   func(body []byte, baseURL string) ([]NewsItem, error)
}

// newsSources 新闻类别注册表：新增类别只需在此注册，校验/抓取/解析自动生效。
var newsSources = map[NewsType]newsSource{
	NewsAcademic: {
		name:    "学业通知",
		url:     academicURL,
		baseURL: jwcBaseURL,
		parse:   parser.ParseAcademicNotifications,
	},
	NewsAnnouncement: {
		name:    "公告通知",
		url:     announceURL,
		baseURL: jwcBaseURL,
		parse:   parser.ParseAcademicNotifications,
	},
	NewsSchool: {
		name:    "学校要闻",
		url:     schoolNewsURL,
		baseURL: newsBaseURL,
		parse:   parser.ParseSchoolNews,
	},
}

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

		if err := s.cacheRepo.SetList(ctx, string(newsType), items, newsListCacheTTL+timeutil.AddRandomTimeShift(-2*time.Minute, 2*time.Minute)); err != nil {
			logger.SysError("写入新闻列表缓存失败: " + err.Error())
		}
		return items, nil
	})
	if err != nil {
		return nil, err
	}
	items, ok := v.([]NewsItem)
	if !ok {
		return nil, fmt.Errorf("新闻列表缓存类型异常: %T", v)
	}
	return items, nil
}

// validNewsType 校验新闻类别是否受支持。
func validNewsType(t NewsType) bool {
	_, ok := newsSources[t]
	return ok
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
	src, ok := newsSources[newsType]
	if !ok {
		return nil, fmt.Errorf("不支持的新闻类别: %s", newsType)
	}

	resp, err := s.client.R().SetContext(ctx).Get(src.url)
	if err != nil {
		return nil, fmt.Errorf("获取新闻失败: %w", err)
	}

	return src.parse(resp.Body(), src.baseURL)
}

// newsOrder 新闻类别遍历顺序，保证 GetAllNews 的错误输出顺序确定。
var newsOrder = []NewsType{NewsAcademic, NewsAnnouncement, NewsSchool}

// GetAllNews 获取全部类别新闻，按时间降序排列
func (s *Service) GetAllNews(ctx context.Context) ([]NewsItem, error) {
	cats := make([]struct {
		typ  NewsType
		name string
	}, 0, len(newsOrder))
	for _, newsType := range newsOrder {
		cats = append(cats, struct {
			typ  NewsType
			name string
		}{newsType, newsSources[newsType].name})
	}

	type result struct {
		items []NewsItem
		err   error
	}
	results := make([]result, len(cats))

	var wg sync.WaitGroup
	for i, cat := range cats {
		wg.Add(1)
		idx, typ := i, cat.typ
		task := func() {
			defer wg.Done()
			items, err := s.GetNews(ctx, typ)
			results[idx] = result{items, err}
		}
		// 协程池配额满时 Go 返回 false 且闭包不会执行：同步执行兜底，
		// 否则 wg.Done 永不被调用，wg.Wait 会永久阻塞调用方（HTTP 处理器）。
		if !gopool.Go(task) {
			task()
		}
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
