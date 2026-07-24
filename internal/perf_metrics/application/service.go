package application

import (
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	perfdb "github.com/domye/campus/storage/database/perf_metrics"
	perfredis "github.com/domye/campus/storage/redis/perf_metrics"
)

// Service 性能监控业务服务
type Service struct {
	dbRepo    *perfdb.Repo
	redisRepo *perfredis.Repo
	cfg       config.PerfMetricsConfig
}

// NewService 创建性能监控服务
func NewService(dbRepo *perfdb.Repo, redisRepo *perfredis.Repo, cfg config.PerfMetricsConfig) *Service {
	Init(int64(cfg.BucketMinutes) * 60)
	return &Service{dbRepo: dbRepo, redisRepo: redisRepo, cfg: cfg}
}

// StartFlushLoop 启动定时刷入协程
func (s *Service) StartFlushLoop(shutdown <-chan struct{}) {
	if !s.cfg.Enabled {
		return
	}
	common.Go(func() {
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

	// 启动后立即 flush 一次
	s.flushCompletedBuckets()
	s.cleanupExpiredMetrics()

	for {
		select {
		case <-ticker.C:
			s.flushCompletedBuckets()
			s.cleanupExpiredMetrics()
		case <-shutdown:
			common.SysLog("perf_metrics flush 协程已退出")
			return
		}
	}
}

func (s *Service) flushCompletedBuckets() {
	currentBucket := BucketStart(time.Now().Unix())
	ctx := context.Background()

	keys, err := s.redisRepo.ScanBucketKeys(ctx)
	if err != nil {
		common.SysError("perf_metrics scan redis keys 失败: " + err.Error())
		return
	}

	for _, ref := range keys {
		if ref.BucketTs >= currentBucket {
			continue
		}

		rc, err := s.redisRepo.GetBucket(ctx, ref.Dimension, ref.Name, ref.BucketTs)
		if err != nil {
			common.SysError(fmt.Sprintf("perf_metrics HGetAll 失败 dim=%s name=%s ts=%d: %s", ref.Dimension, ref.Name, ref.BucketTs, err.Error()))
			continue
		}
		if rc == nil || rc.RequestCount == 0 {
			_ = s.redisRepo.DeleteKey(ctx, ref.Dimension, ref.Name, ref.BucketTs)
			continue
		}

		err = s.dbRepo.UpsertMetric(&perfdb.PerfMetric{
			Dimension:      ref.Dimension,
			Name:           ref.Name,
			BucketTs:       ref.BucketTs,
			RequestCount:   rc.RequestCount,
			SuccessCount:   rc.SuccessCount,
			ErrorCount:     rc.ErrorCount,
			TotalLatencyMs: rc.TotalLatencyMs,
		})
		if err != nil {
			common.SysError(fmt.Sprintf("perf_metrics upsert 失败 dim=%s name=%s ts=%d: %s", ref.Dimension, ref.Name, ref.BucketTs, err.Error()))
			continue
		}

		_ = s.redisRepo.DeleteKey(ctx, ref.Dimension, ref.Name, ref.BucketTs)
	}
}

func (s *Service) cleanupExpiredMetrics() {
	if s.cfg.RetentionDays <= 0 {
		return
	}
	cutoff := int64(s.cfg.RetentionDays) * 24 * 3600
	cutoffTs := time.Now().Unix() - cutoff
	if err := s.dbRepo.DeleteBefore(cutoffTs); err != nil {
		common.SysError("perf_metrics 清理过期数据失败: " + err.Error())
	}
}
