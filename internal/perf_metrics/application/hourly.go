package application

import (
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/internal/perf_metrics/domain"
	perfdb "github.com/domye/campus/storage/database/perf_metrics"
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
		accumulateHourlyRow(m, row)
	}

	// 合并当前活跃桶（Redis 未落盘部分）
	currentBucket := BucketStart(time.Now().Unix())
	if currentBucket >= start.Unix() {
		mergeHourlyRedis(ctx, s.redisRepo, "path", currentBucket, m)
	}

	pathOrder, pathMap, totalLatency := buildHourlyPaths(m)

	// 填充24小时桶 + 计算状态
	hourStart := start.Unix() - (start.Unix() % 3600)
	paths, respOk, respWarn, respErr := finalizeHourlyPaths(pathOrder, pathMap, totalLatency, s.getMonitoredPaths(), hourStart, end.Unix())

	return &domain.HourlySummaryResponse{
		TotalCount:   len(paths),
		OkCount:      respOk,
		WarningCount: respWarn,
		ErrorCount:   respErr,
		Paths:        paths,
	}, nil
}

// accumulateHourlyRow 把一条 DB 行累加到 path+hour 聚合 map（仅 path 维度参与）。
func accumulateHourlyRow(m map[pathHour]counters, row perfdb.PerfMetric) {
	if row.Dimension != "path" {
		return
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

// buildHourlyPaths 按 path 汇总计数。totalLatency 单独累加，
// 避免复用 AvgLatencyMs 字段承载中间态。
func buildHourlyPaths(m map[pathHour]counters) (pathOrder []string, pathMap map[string]*domain.HourlyPath, totalLatency map[string]int64) {
	pathMap = make(map[string]*domain.HourlyPath)
	totalLatency = make(map[string]int64)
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
	return pathOrder, pathMap, totalLatency
}

// finalizeHourlyPaths 按 pathOrder 计算成功率/状态/备注，并把小时桶补齐为连续序列。
// 返回状态计数供汇总响应使用。
func finalizeHourlyPaths(pathOrder []string, pathMap map[string]*domain.HourlyPath, totalLatency map[string]int64, mpList []perfdb.MonitoredPath, hourStart, endUnix int64) (paths []domain.HourlyPath, respOk, respWarn, respErr int) {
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
		p.Note = findPathNote(p.Path, mpList)
		p.HourlyBuckets = fillHourlyBuckets(p.HourlyBuckets, hourStart, endUnix)
		paths = append(paths, *p)
	}
	return paths, respOk, respWarn, respErr
}

// findPathNote 通过通配符匹配返回监控路径的备注；无匹配返回空串。
func findPathNote(path string, mpList []perfdb.MonitoredPath) string {
	for _, mpp := range mpList {
		if matchPath(path, mpp.Path) {
			return mpp.Note
		}
	}
	return ""
}

// fillHourlyBuckets 把已有小时桶补齐为从 hourStart 到 hourEnd 的连续整点序列，空缺补零值桶。
func fillHourlyBuckets(buckets []domain.HourlyBucket, hourStart, endUnix int64) []domain.HourlyBucket {
	hourEnd := endUnix
	hourEnd = hourEnd - (hourEnd % 3600) + 3600
	numHours := int((hourEnd - hourStart) / 3600)

	hourMap := make(map[int64]domain.HourlyBucket, len(buckets))
	for _, b := range buckets {
		hourMap[b.Hour] = b
	}

	full := make([]domain.HourlyBucket, 0, numHours)
	for i := 0; i < numHours; i++ {
		h := hourStart + int64(i)*3600
		if b, ok := hourMap[h]; ok {
			full = append(full, b)
		} else {
			full = append(full, domain.HourlyBucket{Hour: h})
		}
	}
	return full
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
