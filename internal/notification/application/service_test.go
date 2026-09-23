package application

import (
	"github.com/domye/campus/pkg/dbutil"
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/domye/campus/pkg/constants"
	notificationDB "github.com/domye/campus/storage/database/notification"
	notificationCache "github.com/domye/campus/storage/redis/notification"
	"github.com/stretchr/testify/require"
)

// ---------- 通知 DB 仓库 stub ----------

// stubNotifDB 可配置的通知公告仓库替身。
type stubNotifDB struct {
	notif      *notificationDB.Notification
	notifErr   error
	createErr  error
	updateErr  error
	deleteErr  error
	countN     int64
	countErr   error
	list       []notificationDB.Notification
	listErr    error
	latest     *notificationDB.Notification
	latestErr  error
	created    *notificationDB.Notification
	sinceCalls atomic.Int64
	plainCalls atomic.Int64
}

func (s *stubNotifDB) Create(_ context.Context, n *notificationDB.Notification) error {
	s.created = n
	return s.createErr
}
func (s *stubNotifDB) GetByID(_ context.Context, _ int) (*notificationDB.Notification, error) {
	return s.notif, s.notifErr
}
func (s *stubNotifDB) Update(context.Context, *notificationDB.Notification) error { return s.updateErr }
func (s *stubNotifDB) Delete(context.Context, int) error                          { return s.deleteErr }
func (s *stubNotifDB) Count(_ context.Context, _ string) (int64, error)           { return s.countN, s.countErr }
func (s *stubNotifDB) List(_ context.Context, _ string, _, _ int) ([]notificationDB.Notification, error) {
	return s.list, s.listErr
}
func (s *stubNotifDB) GetLatestPublished(_ context.Context) (*notificationDB.Notification, error) {
	s.plainCalls.Add(1)
	return s.latest, s.latestErr
}
func (s *stubNotifDB) GetLatestPublishedSince(_ context.Context, _ time.Time) (*notificationDB.Notification, error) {
	s.sinceCalls.Add(1)
	return s.latest, s.latestErr
}

var _ notificationDB.RepoInterface = (*stubNotifDB)(nil)

// ---------- 通知缓存仓库 stub ----------

// stubNotifCache 可编程缓存替身；getErr 非 nil 表示 miss。
type stubNotifCache struct {
	getErr   error
	setErr   error
	delErr   error
	latest   LatestVO
	getCalls atomic.Int64
	setCalls atomic.Int64
	delCalls atomic.Int64
}

func (c *stubNotifCache) GetLatest(_ context.Context, dest any) error {
	c.getCalls.Add(1)
	if c.getErr != nil {
		return c.getErr
	}
	if d, ok := dest.(*LatestVO); ok {
		*d = c.latest
	}
	return nil
}
func (c *stubNotifCache) SetLatest(context.Context, any, time.Duration) error {
	c.setCalls.Add(1)
	return c.setErr
}
func (c *stubNotifCache) DelLatest(context.Context) error {
	c.delCalls.Add(1)
	return c.delErr
}

var _ notificationCache.CacheRepoInterface = (*stubNotifCache)(nil)

func newNotifService(db *stubNotifDB, cache *stubNotifCache) *Service {
	return NewService(db, cache)
}

func TestCreate_Success(t *testing.T) {
	db := &stubNotifDB{}
	cache := &stubNotifCache{}
	svc := newNotifService(db, cache)

	got, err := svc.Create(context.Background(), &CreateNotificationReq{Title: "标题", Content: "正文"})
	require.NoError(t, err)
	require.Equal(t, "标题", got.Title)
	require.Equal(t, "draft", got.Status, "未指定状态默认草稿")
	require.NotEmpty(t, got.CreatedAt)
	require.Equal(t, int64(1), cache.delCalls.Load(), "创建后应失效最新缓存")
}

func TestCreate_PreservesStatus(t *testing.T) {
	db := &stubNotifDB{}
	svc := newNotifService(db, &stubNotifCache{})

	got, err := svc.Create(context.Background(), &CreateNotificationReq{Title: "t", Content: "c", Status: "published"})
	require.NoError(t, err)
	require.Equal(t, "published", got.Status)
	require.Equal(t, "published", db.created.Status)
}

func TestCreate_DBError(t *testing.T) {
	db := &stubNotifDB{createErr: errors.New("db down")}
	svc := newNotifService(db, &stubNotifCache{})

	_, err := svc.Create(context.Background(), &CreateNotificationReq{Title: "t"})
	require.Contains(t, err.Error(), "创建通知失败")
}

func TestUpdate_Success(t *testing.T) {
	now := time.Now()
	db := &stubNotifDB{notif: &notificationDB.Notification{ID: 1, Title: "旧", Content: "旧", Status: "draft", CreatedAt: now, UpdatedAt: now}}
	cache := &stubNotifCache{}
	svc := newNotifService(db, cache)

	got, err := svc.Update(context.Background(), 1, &UpdateNotificationReq{Title: "新", Content: "新正文", Status: "published"})
	require.NoError(t, err)
	require.Equal(t, "新", got.Title)
	require.Equal(t, "published", got.Status)
	require.Equal(t, int64(1), cache.delCalls.Load(), "更新后应失效最新缓存")
}

func TestUpdate_NotFound(t *testing.T) {
	db := &stubNotifDB{notifErr: errors.New("not found")}
	svc := newNotifService(db, &stubNotifCache{})

	_, err := svc.Update(context.Background(), 99, &UpdateNotificationReq{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "通知不存在")
}

func TestUpdate_DBError(t *testing.T) {
	db := &stubNotifDB{notif: &notificationDB.Notification{ID: 1}, updateErr: errors.New("db down")}
	svc := newNotifService(db, &stubNotifCache{})

	_, err := svc.Update(context.Background(), 1, &UpdateNotificationReq{})
	require.Contains(t, err.Error(), "更新通知失败")
}

func TestDelete_Success(t *testing.T) {
	db := &stubNotifDB{}
	cache := &stubNotifCache{}
	svc := newNotifService(db, cache)

	require.NoError(t, svc.Delete(context.Background(), 1))
	require.Equal(t, int64(1), cache.delCalls.Load())
}

func TestDelete_DBError(t *testing.T) {
	db := &stubNotifDB{deleteErr: errors.New("db down")}
	svc := newNotifService(db, &stubNotifCache{})

	require.Contains(t, svc.Delete(context.Background(), 1).Error(), "删除通知失败")
}

func TestList_Success(t *testing.T) {
	now := time.Now()
	db := &stubNotifDB{
		countN: 2,
		list: []notificationDB.Notification{
			{ID: 1, Title: "A", Status: "published", CreatedAt: now, UpdatedAt: now},
			{ID: 2, Title: "B", Status: "draft", CreatedAt: now, UpdatedAt: now},
		},
	}
	svc := newNotifService(db, &stubNotifCache{})

	got, err := svc.List(context.Background(), &Query{Page: 1, Size: 10})
	require.NoError(t, err)
	require.Equal(t, int64(2), got.Total)
	rows, ok := got.Rows.([]VO)
	require.True(t, ok)
	require.Len(t, rows, 2)
	require.Equal(t, "A", rows[0].Title)
}

func TestList_CountError(t *testing.T) {
	db := &stubNotifDB{countErr: errors.New("db down")}
	svc := newNotifService(db, &stubNotifCache{})

	_, err := svc.List(context.Background(), &Query{Page: 1, Size: 10})
	require.Contains(t, err.Error(), "查询通知总数失败")
}

func TestList_ListError(t *testing.T) {
	db := &stubNotifDB{countN: 0, listErr: errors.New("db down")}
	svc := newNotifService(db, &stubNotifCache{})

	_, err := svc.List(context.Background(), &Query{Page: 1, Size: 10})
	require.Contains(t, err.Error(), "查询通知列表失败")
}

func TestGetLatest_CacheHit(t *testing.T) {
	db := &stubNotifDB{}
	cache := &stubNotifCache{latest: LatestVO{ID: 5, Title: "缓存公告", CreatedAt: "2026-01-01 00:00:00"}}
	svc := newNotifService(db, cache)

	got, err := svc.GetLatest(context.Background(), "")
	require.NoError(t, err)
	require.Equal(t, "缓存公告", got.Title)
	require.Equal(t, int64(0), db.plainCalls.Load(), "缓存命中不应回源 DB")
}

func TestGetLatest_CacheStaleFallToDB(t *testing.T) {
	// 缓存时间早于 since，判定非更新，回源 DB。
	db := &stubNotifDB{latest: &notificationDB.Notification{ID: 9, Title: "DB公告", CreatedAt: time.Now()}}
	cache := &stubNotifCache{latest: LatestVO{ID: 5, CreatedAt: "2026-01-01 00:00:00"}}
	svc := newNotifService(db, cache)

	got, err := svc.GetLatest(context.Background(), "2026-06-01 00:00:00")
	require.NoError(t, err)
	require.Equal(t, "DB公告", got.Title)
	require.Equal(t, int64(1), db.sinceCalls.Load(), "缓存过期且 since 可解析应走 GetLatestPublishedSince")
	require.Equal(t, int64(0), db.plainCalls.Load())
	require.Equal(t, int64(1), cache.setCalls.Load(), "回源后应回填缓存")
}

func TestGetLatest_SinceParsed(t *testing.T) {
	// since 可解析时走 GetLatestPublishedSince。
	db := &stubNotifDB{latest: &notificationDB.Notification{ID: 1, Title: "x"}}
	svc := newNotifService(db, &stubNotifCache{getErr: errors.New("miss")})

	_, err := svc.GetLatest(context.Background(), "2026-06-01 00:00:00")
	require.NoError(t, err)
	require.Equal(t, int64(1), db.sinceCalls.Load())
	require.Equal(t, int64(0), db.plainCalls.Load())
}

func TestGetLatest_InvalidSinceFallsBack(t *testing.T) {
	// since 非空但无法解析时回退 GetLatestPublished。
	db := &stubNotifDB{latest: &notificationDB.Notification{ID: 1, Title: "x"}}
	svc := newNotifService(db, &stubNotifCache{getErr: errors.New("miss")})

	_, err := svc.GetLatest(context.Background(), "not-a-time")
	require.NoError(t, err)
	require.Equal(t, int64(1), db.plainCalls.Load())
	require.Equal(t, int64(0), db.sinceCalls.Load())
}

func TestGetLatest_NoNotification(t *testing.T) {
	// 无已发布通知时不应报错，返回空结果（记录不存在是正常状态）。
	db := &stubNotifDB{latestErr: dbutil.ErrNotFound}
	svc := newNotifService(db, &stubNotifCache{getErr: errors.New("miss")})

	got, err := svc.GetLatest(context.Background(), "")
	require.NoError(t, err)
	require.Equal(t, &LatestVO{}, got, "无通知应返回空视图而非错误")
}

func TestGetLatest_DBError(t *testing.T) {
	db := &stubNotifDB{latestErr: errors.New("db down")}
	svc := newNotifService(db, &stubNotifCache{getErr: errors.New("miss")})

	_, err := svc.GetLatest(context.Background(), "")
	require.EqualError(t, err, "db down")
}

// TestGetLatest_CreatedAtFormat 回源后写入缓存的时间采用标准格式。
// 用固定时间构造输入，避免两次 time.Now() 跨秒边界导致的偶发失败。
func TestGetLatest_CreatedAtFormat(t *testing.T) {
	fixed := time.Date(2024, 1, 2, 3, 4, 5, 0, time.Local)
	db := &stubNotifDB{latest: &notificationDB.Notification{ID: 1, Title: "x", CreatedAt: fixed}}
	svc := newNotifService(db, &stubNotifCache{getErr: errors.New("miss")})

	got, err := svc.GetLatest(context.Background(), "")
	require.NoError(t, err)
	require.Equal(t, fixed.Format(constants.TimeFormatDateTime), got.CreatedAt)
}
