package application

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/domye/campus/config"
	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/pkg/logger"
	perfdb "github.com/domye/campus/storage/database/perf_metrics"
	perfredis "github.com/domye/campus/storage/redis/perf_metrics"
)

// Service 性能监控业务服务
type Service struct {
	dbRepo      *perfdb.Repo
	redisRepo   *perfredis.Repo
	cfg         config.PerfMetricsConfig
	pathCache   []perfdb.MonitoredPath
	pathCacheMu sync.RWMutex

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

func (s *Service) flushLoop(shutdown <-chan struct{}) {
	interval := s.cfg.FlushInterval
	if interval <= 0 {
		interval = 5
	}
	ticker := time.NewTicker(time.Duration(interval) * time.Minute)
	defer ticker.Stop()

	// 启动后立即执行一次
	s.refreshMonitoredPaths()
	s.syncPendingSet()
	s.flushCompletedBuckets()
	s.cleanupExpiredMetrics()

	for {
		select {
		case <-ticker.C:
			s.refreshMonitoredPaths()
			s.flushCompletedBuckets()
			s.cleanupExpiredMetrics()
		case <-shutdown:
			// 退出前完成最终 flush + cleanup，防止数据丢失
			logger.SysLog("perf_metrics flush 协程收到退出信号，执行最终刷入...")
			s.flushCompletedBuckets()
			s.cleanupExpiredMetrics()
			logger.SysLog("perf_metrics flush 协程已退出")
			s.doneOnce.Do(func() { close(s.done) })
			return
		}
	}
}

// flushCompletedBuckets 将已完成的 Redis 桶刷入 DB。
// 使用 delete-then-upsert 顺序防止因重试导致数据翻倍（B1 修复）。
func (s *Service) flushCompletedBuckets() {
	currentBucket := BucketStart(time.Now().Unix())
	ctx := context.Background()

	// 优先从 pending set 读取待 flush 引用，避免全量 SCAN
	keys, err := s.redisRepo.GetPendingMembers(ctx)
	if err != nil {
		logger.SysError("perf_metrics read pending set 失败: " + err.Error())
		return
	}
	if len(keys) == 0 {
		return
	}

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

		// delete-then-upsert：先删 Redis 再写入 DB。
		// 若删除失败，跳过此桶，下次 flush 重试，防止数据翻倍。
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

	if len(pending) > 0 {
		if err := s.dbRepo.UpsertMetrics(pending); err != nil {
			logger.SysError(fmt.Sprintf("perf_metrics batch upsert 失败: %s, 开始恢复 Redis 数据...", err.Error()))
			// 恢复 Redis 数据：upsert 失败但 Redis 中已删除，防止永久丢失
			for _, m := range pending {
				if rerr := s.redisRepo.RestoreKey(ctx, m.Dimension, m.Name, m.BucketTs, m.RequestCount, m.SuccessCount, m.ErrorCount, m.TotalLatencyMs); rerr != nil {
					logger.SysError(fmt.Sprintf("perf_metrics restore key 失败 dim=%s name=%s ts=%d: %s", m.Dimension, m.Name, m.BucketTs, rerr.Error()))
				}
			}
		} else {
			// upsert 成功后从 pending set 移除已处理的引用
			for _, m := range pending {
				_ = s.redisRepo.RemovePending(ctx, m.Dimension, m.Name, m.BucketTs)
			}
		}
	}
}

func (s *Service) cleanupExpiredMetrics() {
	if s.cfg.RetentionDays <= 0 {
		return
	}
	cutoff := int64(s.cfg.RetentionDays) * 24 * 3600
	cutoffTs := time.Now().Unix() - cutoff
	if err := s.dbRepo.DeleteBefore(cutoffTs); err != nil {
		logger.SysError("perf_metrics 清理过期数据失败: " + err.Error())
	}
}

// syncPendingSet 启动时重建 pending set，确保重启无遗漏。
func (s *Service) syncPendingSet() {
	ctx := context.Background()
	if err := s.redisRepo.SyncPendingSet(ctx); err != nil {
		logger.SysError("perf_metrics sync pending set 失败: " + err.Error())
	}
}

// refreshMonitoredPaths 刷新受控路径缓存
func (s *Service) refreshMonitoredPaths() {
	paths, err := s.dbRepo.ListMonitoredPaths()
	if err != nil || paths == nil {
		return
	}
	s.pathCacheMu.Lock()
	s.pathCache = paths
	s.pathCacheMu.Unlock()
}

// getMonitoredPaths 安全读取缓存的受控路径列表
func (s *Service) getMonitoredPaths() []perfdb.MonitoredPath {
	s.pathCacheMu.RLock()
	defer s.pathCacheMu.RUnlock()
	return s.pathCache
}

// GetMonitoredPaths 公开返回当前缓存的受控路径列表（并发安全快照）。
func (s *Service) GetMonitoredPaths() []perfdb.MonitoredPath {
	return s.getMonitoredPaths()
}
