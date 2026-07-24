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

// StartFlushLoop 启动定时刷入协程
func StartFlushLoop(shutdown <-chan struct{}, cfg config.PerfMetricsConfig, dbRepo *perfdb.Repo, redisRepo *perfredis.Repo) {
	if !cfg.Enabled {
		return
	}
	common.Go(func() {
		flushLoop(shutdown, cfg, dbRepo, redisRepo)
	})
}

func flushLoop(shutdown <-chan struct{}, cfg config.PerfMetricsConfig, dbRepo *perfdb.Repo, redisRepo *perfredis.Repo) {
	interval := cfg.FlushInterval
	if interval <= 0 {
		interval = 5
	}
	ticker := time.NewTicker(time.Duration(interval) * time.Minute)
	defer ticker.Stop()

	// 启动后立即 flush 一次
	flushCompletedBuckets(dbRepo, redisRepo)
	cleanupExpiredMetrics(cfg, dbRepo)

	for {
		select {
		case <-ticker.C:
			flushCompletedBuckets(dbRepo, redisRepo)
			cleanupExpiredMetrics(cfg, dbRepo)
		case <-shutdown:
			common.SysLog("perf_metrics flush 协程已退出")
			return
		}
	}
}

func flushCompletedBuckets(dbRepo *perfdb.Repo, redisRepo *perfredis.Repo) {
	currentBucket := BucketStart(time.Now().Unix())
	ctx := context.Background()

	keys, err := redisRepo.ScanBucketKeys(ctx)
	if err != nil {
		common.SysError("perf_metrics scan redis keys 失败: " + err.Error())
		return
	}

	for _, ref := range keys {
		// 只处理已关闭的桶（bucketTs < currentBucket）
		if ref.BucketTs >= currentBucket {
			continue
		}

		rc, err := redisRepo.GetBucket(ctx, ref.Dimension, ref.Name, ref.BucketTs)
		if err != nil {
			common.SysError(fmt.Sprintf("perf_metrics HGetAll 失败 dim=%s name=%s ts=%d: %s", ref.Dimension, ref.Name, ref.BucketTs, err.Error()))
			continue
		}
		if rc == nil || rc.RequestCount == 0 {
			// 空桶直接删除
			_ = redisRepo.DeleteKey(ctx, ref.Dimension, ref.Name, ref.BucketTs)
			continue
		}

		// Upsert 到 DB
		err = dbRepo.UpsertMetric(&perfdb.PerfMetric{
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

		// 删除 Redis key
		_ = redisRepo.DeleteKey(ctx, ref.Dimension, ref.Name, ref.BucketTs)
	}
}

func cleanupExpiredMetrics(cfg config.PerfMetricsConfig, dbRepo *perfdb.Repo) {
	if cfg.RetentionDays <= 0 {
		return
	}
	cutoff := (int64(cfg.RetentionDays) * 24 * 3600)
	cutoffTs := time.Now().Unix() - cutoff
	if err := dbRepo.DeleteBefore(cutoffTs); err != nil {
		common.SysError("perf_metrics 清理过期数据失败: " + err.Error())
	}
}
