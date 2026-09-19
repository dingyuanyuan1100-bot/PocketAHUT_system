package application

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/domye/campus/config"
	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/pkg/logger"
	perfdb "github.com/domye/campus/storage/database/perf_metrics"
	perfredis "github.com/domye/campus/storage/redis/perf_metrics"
)

// Service 性能监控业务服务
type Service struct {
	dbRepo    *perfdb.Repo
	redisRepo *perfredis.Repo
	cfg       config.PerfMetricsConfig
	// ponytail: atomic.Pointer 替代 RWMutex 保护的 pathCache：
	// 路径列表只在 flush loop 里每 N 分钟写一次，读热路径每请求都走，
	// atomic.Pointer 读端零锁竞争，写端只做一次 Store。
	pathCache atomic.Pointer[[]perfdb.MonitoredPath]

	done     chan struct{} // flush loop 退出信号（含最终 flush 完成）
	doneOnce sync.Once
}

// NewService 创建性能监控服务
func NewService(dbRepo *perfdb.Repo, redisRepo *perfredis.Repo, cfg config.PerfMetricsConfig) *Service {
	Init(int64(cfg.BucketMinutes) * 60)
	svc := &Service{dbRepo: dbRepo, redisRepo: redisRepo, cfg: cfg, done: make(chan struct{})}
	svc.refreshMonitoredPaths()
	return svc
}

// Done 返回 flush loop 退出信号（关闭表示 flush loop 已退出且完成最终 flush）。
// 未启用或未启动时 channel 立即关闭。支持并发调用。
func (s *Service) Done() <-chan struct{} {
	return s.done
}

// StartFlushLoop 启动定时刷入协程和受控路径缓存刷新
func (s *Service) StartFlushLoop(shutdown <-chan struct{}) {
	if s.cfg.Enabled == nil || !*s.cfg.Enabled {
		// 未启用时立即标记完成，避免调用方阻塞等待。
		s.doneOnce.Do(func() { close(s.done) })
		return
	}
	gopool.Go(func() {
		s.flushLoop(shutdown)
	})
}

// flushTimeout 一轮 flush 的总上界（Redis 读 + DB 写入）。
// flush loop 是单线程串行执行的：任一依赖挂起若无上界，会永久卡住后续所有桶的落库。
const flushTimeout = 30 * time.Second

func (s *Service) flushLoop(shutdown <-chan struct{}) {
	interval := s.cfg.FlushInterval
	if interval <= 0 {
		interval = 5
	}
	ticker := time.NewTicker(time.Duration(interval) * time.Minute)
	defer ticker.Stop()

	// 启动后立即执行一次：先重建 pending set，再落库
	s.refreshMonitoredPaths()
	s.syncPendingSet()
	s.flushRound()

	for {
		select {
		case <-ticker.C:
			s.refreshMonitoredPaths()
			s.flushRound()
		case <-shutdown:
			// 退出前完成最终 flush + cleanup，防止数据丢失
			logger.SysLog("perf_metrics flush 协程收到退出信号，执行最终刷入...")
			s.flushRound()
			logger.SysLog("perf_metrics flush 协程已退出")
			s.doneOnce.Do(func() { close(s.done) })
			return
		}
	}
}

// flushRound 执行一轮「入队 pending → 落库 → 清理过期」，整轮受 flushTimeout 约束。
// 启动首轮额外做一次 pending set 重建。
func (s *Service) flushRound() {
	ctx, cancel := context.WithTimeout(context.Background(), flushTimeout)
	defer cancel()

	s.flushCompletedBuckets(ctx)
	s.cleanupExpiredMetrics(ctx)
}

// flushCompletedBuckets 将已完成的 Redis 桶刷入 DB。
// 使用 delete-then-upsert 顺序防止因重试导致数据翻倍（B1 修复）。
func (s *Service) flushCompletedBuckets(ctx context.Context) {
	currentBucket := BucketStart(time.Now().Unix())

	// 优先从 pending set 读取待 flush 引用，避免全量 SCAN
	keys, err := s.redisRepo.GetPendingMembers(ctx)
	if err != nil {
		logger.SysError("perf_metrics read pending set 失败: " + err.Error())
		return
	}
	if len(keys) == 0 {
		return
	}

	pending := s.collectFlushableBuckets(ctx, keys, currentBucket)
	if len(pending) == 0 {
		return
	}
	s.persistPending(ctx, pending)
}

// collectFlushableBuckets 把已完成且已从 Redis 删除的桶转换为待落库记录。
// 采用 delete-then-upsert 顺序：删除失败则跳过该桶，下次 flush 重试，避免数据翻倍。
func (s *Service) collectFlushableBuckets(ctx context.Context, keys []perfredis.BucketKeyRef, currentBucket int64) []*perfdb.PerfMetric {
	var pending []*perfdb.PerfMetric
	for _, ref := range keys {
		if ref.BucketTs >= currentBucket {
			continue
		}

		rc, err := s.redisRepo.GetBucket(ctx, ref.Dimension, ref.Name, ref.BucketTs)
		if err != nil {
			logger.SysError(fmt.Sprintf("perf_metrics HGetAll 失败 dim=%s name=%s ts=%d: %s", ref.Dimension, ref.Name, ref.BucketTs, err.Error()))
			continue
		}
		if rc == nil || rc.RequestCount == 0 {
			_ = s.redisRepo.DeleteKey(ctx, ref.Dimension, ref.Name, ref.BucketTs)
			_ = s.redisRepo.RemovePending(ctx, ref.Dimension, ref.Name, ref.BucketTs)
			continue
		}

		if err := s.redisRepo.DeleteKey(ctx, ref.Dimension, ref.Name, ref.BucketTs); err != nil {
			logger.SysError(fmt.Sprintf("perf_metrics flush delete key 失败 dim=%s name=%s ts=%d: %s，跳过", ref.Dimension, ref.Name, ref.BucketTs, err.Error()))
			continue
		}

		pending = append(pending, &perfdb.PerfMetric{
			Dimension:      ref.Dimension,
			Name:           ref.Name,
			BucketTs:       ref.BucketTs,
			RequestCount:   rc.RequestCount,
			SuccessCount:   rc.SuccessCount,
			ErrorCount:     rc.ErrorCount,
			TotalLatencyMs: rc.TotalLatencyMs,
		})
	}
	return pending
}

// persistPending 批量写入 DB：失败时把已删除的 Redis 数据恢复回去，避免永久丢失；
// 成功则从 pending set 移除引用。
func (s *Service) persistPending(ctx context.Context, pending []*perfdb.PerfMetric) {
	if err := s.dbRepo.UpsertMetrics(pending); err != nil {
		logger.SysError(fmt.Sprintf("perf_metrics batch upsert 失败: %s, 开始恢复 Redis 数据...", err.Error()))
		for _, m := range pending {
			if rerr := s.redisRepo.RestoreKey(ctx, m.Dimension, m.Name, m.BucketTs, m.RequestCount, m.SuccessCount, m.ErrorCount, m.TotalLatencyMs); rerr != nil {
				logger.SysError(fmt.Sprintf("perf_metrics restore key 失败 dim=%s name=%s ts=%d: %s", m.Dimension, m.Name, m.BucketTs, rerr.Error()))
			}
		}
		return
	}

	for _, m := range pending {
		_ = s.redisRepo.RemovePending(ctx, m.Dimension, m.Name, m.BucketTs)
	}
}

func (s *Service) cleanupExpiredMetrics(ctx context.Context) {
	if s.cfg.RetentionDays <= 0 {
		return
	}
	cutoff := int64(s.cfg.RetentionDays) * 24 * 3600
	cutoffTs := time.Now().Unix() - cutoff
	if err := s.dbRepo.DeleteBefore(ctx, cutoffTs); err != nil {
		logger.SysError("perf_metrics 清理过期数据失败: " + err.Error())
	}
}

// syncPendingSet 启动时重建 pending set，确保重启无遗漏。
func (s *Service) syncPendingSet() {
	ctx, cancel := context.WithTimeout(context.Background(), flushTimeout)
	defer cancel()
	if err := s.redisRepo.SyncPendingSet(ctx); err != nil {
		logger.SysError("perf_metrics sync pending set 失败: " + err.Error())
	}
}

// refreshMonitoredPaths 刷新受控路径缓存（写端：flush loop 每 N 分钟调用一次）
func (s *Service) refreshMonitoredPaths() {
	paths, err := s.dbRepo.ListMonitoredPaths()
	if err != nil || paths == nil {
		return
	}
	s.pathCache.Store(&paths)
}

// getMonitoredPaths 读端：atomic.Load 无锁，热路径零竞争
func (s *Service) getMonitoredPaths() []perfdb.MonitoredPath {
	p := s.pathCache.Load()
	if p == nil {
		return nil
	}
	return *p
}

// GetMonitoredPaths 公开返回当前缓存的受控路径列表（并发安全快照）。
func (s *Service) GetMonitoredPaths() []perfdb.MonitoredPath {
	return s.getMonitoredPaths()
}
