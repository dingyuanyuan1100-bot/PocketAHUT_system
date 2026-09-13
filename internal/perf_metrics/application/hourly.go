package application

import (
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/internal/perf_metrics/domain"
	perfredis "github.com/domye/campus/storage/redis/perf_metrics"
)

// QueryHourlySummary 返回每个监控路径近24h的每小时聚合，供前端渲染趋势条
// safe for concurrent calls
func (s *Service) QueryHourlySummary(ctx context.Context) (*domain.HourlySummaryResponse, error) {
	end := time.Now()
	start := end.Add(-24 * time.Hour)

	dbRows, err := s.dbRepo.QuerySummaryAll(start.Unix(), end.Unix())
	if err != nil {
		// 与 QuerySummary 一致：DB 主源故障显式报错，避免静默返回空趋势数据。
		return nil, fmt.Errorf("查询性能监控趋势失败: %w", err)
	}

	// 按 path + hour 聚合
	m := make(map[pathHour]counters)
	for _, row := range dbRows {
		if row.Dimension != "path" {
			continue
		}
		hour := row.BucketTs - (row.BucketTs % 3600)
		k := pathHour{path: row.Name, hour: hour}
		c := m[k]
		c.requestCount += row.RequestCount
		c.successCount += row.SuccessCount
		c.errorCount += row.ErrorCount
		c.totalLatencyMs += row.TotalLatencyMs
		m[k] = c
	}

	// 合并当前活跃桶（Redis 未落盘部分）
	currentBucket := BucketStart(time.Now().Unix())
	if currentBucket >= start.Unix() {
		mergeHourlyRedis(ctx, s.redisRepo, "path", currentBucket, m)
	}

	// 按 path 汇总（totalLatency 单独累加，避免复用 AvgLatencyMs 字段承载中间态）
	pathMap := make(map[string]*domain.HourlyPath)
	totalLatency := make(map[string]int64)
	var pathOrder []string
	for k, c := range m {
		if _, ok := pathMap[k.path]; !ok {
			pathOrder = append(pathOrder, k.path)
			pathMap[k.path] = &domain.HourlyPath{Path: k.path}
		}
		p := pathMap[k.path]
		p.RequestCount += int(c.requestCount)
		p.SuccessCount += int(c.successCount)
		p.ErrorCount += int(c.errorCount)
		totalLatency[k.path] += c.totalLatencyMs
		p.HourlyBuckets = append(p.HourlyBuckets, domain.HourlyBucket{
			Hour:         k.hour,
			RequestCount: int(c.requestCount),
			SuccessCount: int(c.successCount),
			AvgLatencyMs: float64(avg(c.totalLatencyMs, c.requestCount)),
		})
	}

	// 填充24小时桶 + 计算状态
	hourStart := start.Unix() - (start.Unix() % 3600)

	// 获取监控路径备注作为展示名称
	mpList := s.getMonitoredPaths()

	var paths []domain.HourlyPath
	var respOk, respWarn, respErr int
	for _, name := range pathOrder {
		p := pathMap[name]
		p.SuccessRate = calcRate(int64(p.SuccessCount), int64(p.RequestCount))
		p.AvgLatencyMs = float64(avg(totalLatency[name], int64(p.RequestCount)))
		switch {
		case p.SuccessRate >= 95:
			p.Status = "ok"
			respOk++
		case p.SuccessRate >= 80:
			p.Status = "warning"
			respWarn++
		default:
			p.Status = "error"
			respErr++
		}
		// 通过通配符匹配获取备注
		for _, mpp := range mpList {
			if matchPath(p.Path, mpp.Path) {
				p.Note = mpp.Note
				break
			}
		}
		hourMap := make(map[int64]domain.HourlyBucket, len(p.HourlyBuckets))
		for _, b := range p.HourlyBuckets {
			hourMap[b.Hour] = b
		}

		// 计算需要覆盖的整点桶数（从 hourStart 到当前小时末尾）
		hourEnd := end.Unix()
		hourEnd = hourEnd - (hourEnd % 3600) + 3600
		numHours := int((hourEnd - hourStart) / 3600)

		var fullBuckets []domain.HourlyBucket
		for i := 0; i < numHours; i++ {
			h := hourStart + int64(i)*3600
			if b, ok := hourMap[h]; ok {
				fullBuckets = append(fullBuckets, b)
			} else {
				fullBuckets = append(fullBuckets, domain.HourlyBucket{Hour: h})
			}
		}
		p.HourlyBuckets = fullBuckets
		paths = append(paths, *p)
	}

	return &domain.HourlySummaryResponse{
		TotalCount:   len(paths),
		OkCount:      respOk,
		WarningCount: respWarn,
		ErrorCount:   respErr,
		Paths:        paths,
	}, nil
}

// mergeHourlyRedis 把当前活跃 Redis 桶合并到 hourly 聚合 map
func mergeHourlyRedis(ctx context.Context, repo *perfredis.Repo, dimension string, bucketTs int64, out map[pathHour]counters) {
	refs, err := repo.GetPendingMembers(ctx)
	if err != nil {
		return
	}
	for _, ref := range refs {
		if ref.Dimension != dimension || ref.BucketTs != bucketTs {
			continue
		}
		rc, err := repo.GetBucket(ctx, ref.Dimension, ref.Name, ref.BucketTs)
		if err != nil || rc == nil || rc.RequestCount == 0 {
			continue
		}
		hour := bucketTs - (bucketTs % 3600)
		k := pathHour{path: ref.Name, hour: hour}
		c := out[k]
		c.requestCount += rc.RequestCount
		c.successCount += rc.SuccessCount
		c.errorCount += rc.ErrorCount
		c.totalLatencyMs += rc.TotalLatencyMs
		out[k] = c
	}
}
