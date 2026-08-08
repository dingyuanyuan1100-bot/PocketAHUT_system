package application

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	newsdomain "github.com/domye/campus/internal/news/domain"
	"github.com/stretchr/testify/require"
)

// fakeNewsCache 测试用缓存仓库：可配置命中结果，记录写入。
type fakeNewsCache struct {
	mu         sync.Mutex
	hit        bool // true 时 GetList 返回预置数据（模拟缓存命中）
	items      []newsdomain.NewsItem
	articleHit bool // true 时 GetArticle 返回预置文章（模拟缓存命中）
	article    newsdomain.ArticleContent
	setCalls   atomic.Int64
}

func (f *fakeNewsCache) GetList(ctx context.Context, newsType string, dest any) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.hit {
		return errCacheMiss
	}
	*(dest.(*[]newsdomain.NewsItem)) = f.items
	return nil
}

func (f *fakeNewsCache) SetList(ctx context.Context, newsType string, val any, ttl time.Duration) error {
	f.setCalls.Add(1)
	return nil
}

func (f *fakeNewsCache) GetArticle(ctx context.Context, urlHash string, viaVPN bool, dest any) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.articleHit {
		return errCacheMiss
	}
	*(dest.(*newsdomain.ArticleContent)) = f.article
	return nil
}

func (f *fakeNewsCache) SetArticle(ctx context.Context, urlHash string, viaVPN bool, val any, ttl time.Duration) error {
	return nil
}

var errCacheMiss = errCacheMissType{}

type errCacheMissType struct{}

func (errCacheMissType) Error() string { return "cache miss" }

func newTestNewsService(cache *fakeNewsCache, fetch func(ctx context.Context, newsType NewsType) ([]NewsItem, error)) *Service {
	s := &Service{
		cacheRepo: cache,
	}
	if fetch != nil {
		s.fetchNewsFn = fetch
	}
	return s
}

// TestGetNews_CacheHitNoFetch 验证缓存命中时不触发上游抓取。
func TestGetNews_CacheHitNoFetch(t *testing.T) {
	cache := &fakeNewsCache{hit: true, items: []newsdomain.NewsItem{{Title: "cached"}}}
	var fetchCalls atomic.Int64
	svc := newTestNewsService(cache, func(ctx context.Context, newsType NewsType) ([]NewsItem, error) {
		fetchCalls.Add(1)
		return []NewsItem{{Title: "fresh"}}, nil
	})

	items, err := svc.GetNews(context.Background(), NewsAcademic)
	require.NoError(t, err)
	require.Equal(t, "cached", items[0].Title)
	require.Equal(t, int64(0), fetchCalls.Load(), "缓存命中不应触发上游抓取")
}

// TestGetNews_ConcurrentMissSingleFetch 验证并发缓存 miss 时 singleflight 只触发一次上游抓取。
func TestGetNews_ConcurrentMissSingleFetch(t *testing.T) {
	cache := &fakeNewsCache{hit: false}
	var fetchCalls atomic.Int64
	svc := newTestNewsService(cache, func(ctx context.Context, newsType NewsType) ([]NewsItem, error) {
		fetchCalls.Add(1)
		time.Sleep(50 * time.Millisecond) // 模拟上游耗时，放大并发窗口
		return []NewsItem{{Title: "fresh"}}, nil
	})

	const workers = 20
	var wg sync.WaitGroup
	errs := make([]error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = svc.GetNews(context.Background(), NewsAcademic)
		}(i)
	}
	wg.Wait()

	for i, err := range errs {
		require.NoError(t, err, "worker %d 不应报错", i)
	}
	require.Equal(t, int64(1), fetchCalls.Load(), "并发 miss 应只触发一次上游抓取")
	require.Equal(t, int64(1), cache.setCalls.Load(), "应写缓存一次")
}

// TestGetNews_FetchError 验证上游失败时错误向上返回。
func TestGetNews_FetchError(t *testing.T) {
	cache := &fakeNewsCache{hit: false}
	svc := newTestNewsService(cache, func(ctx context.Context, newsType NewsType) ([]NewsItem, error) {
		return nil, errCacheMiss
	})

	_, err := svc.GetNews(context.Background(), NewsAcademic)
	require.Error(t, err)
}

// TestGetNews_InvalidType 验证非法类别返回错误（不触发 fetch）。
func TestGetNews_InvalidType(t *testing.T) {
	cache := &fakeNewsCache{hit: false}
	var fetchCalls atomic.Int64
	svc := newTestNewsService(cache, func(ctx context.Context, newsType NewsType) ([]NewsItem, error) {
		fetchCalls.Add(1)
		return nil, nil
	})

	_, err := svc.GetNews(context.Background(), NewsType("unknown"))
	require.Error(t, err)
	require.Equal(t, int64(0), fetchCalls.Load())
}

// TestGetNews_CtxPropagatedToFetch 验证请求 ctx 传递给上游抓取（取消可传播）。
func TestGetNews_CtxPropagatedToFetch(t *testing.T) {
	cache := &fakeNewsCache{hit: false}
	gotCtx := make(chan context.Context, 1)
	svc := newTestNewsService(cache, func(ctx context.Context, newsType NewsType) ([]NewsItem, error) {
		gotCtx <- ctx
		return []NewsItem{{Title: "ok"}}, nil
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, err := svc.GetNews(ctx, NewsAcademic)
	require.NoError(t, err)

	select {
	case fc := <-gotCtx:
		require.Equal(t, ctx, fc, "上游抓取应收到请求 ctx")
	default:
		t.Fatal("上游抓取未被调用")
	}
}
