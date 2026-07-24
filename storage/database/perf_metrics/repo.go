package perfmetricsdb

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// PerfMetric 桶聚合数据模型
type PerfMetric struct {
	ID             int64     `gorm:"primaryKey;autoIncrement"`
	Dimension      string    `gorm:"type:varchar(10);not null;uniqueIndex:idx_perf_dim_name_bucket,priority:1"`
	Name           string    `gorm:"type:varchar(255);not null;uniqueIndex:idx_perf_dim_name_bucket,priority:2"`
	BucketTs       int64     `gorm:"not null;uniqueIndex:idx_perf_dim_name_bucket,priority:3;index:idx_perf_bucket_ts"`
	RequestCount   int64     `gorm:"default:0"`
	SuccessCount   int64     `gorm:"default:0"`
	ErrorCount     int64     `gorm:"default:0"`
	TotalLatencyMs int64     `gorm:"default:0"`
	CreatedAt      time.Time `gorm:"autoCreateTime"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime"`
}

func (PerfMetric) TableName() string {
	return "perf_metrics"
}

// MonitoredPath 受控路径配置
type MonitoredPath struct {
	ID        int       `gorm:"primaryKey;autoIncrement"`
	Path      string    `gorm:"type:varchar(255);not null;uniqueIndex"`
	Enabled   bool      `gorm:"default:true"`
	Visible   bool      `gorm:"default:true"`
	Note      string    `gorm:"type:varchar(255)"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (MonitoredPath) TableName() string {
	return "perf_monitored_paths"
}

// ---------- PerfMetric Repo ----------

type RepoInterface interface {
	UpsertMetric(metric *PerfMetric) error
	QueryMetrics(dimension, name string, startTs, endTs int64) ([]PerfMetric, error)
	QuerySummaryAll(startTs, endTs int64) ([]PerfMetric, error)
	QueryAllPaths(startTs, endTs int64) ([]PerfMetric, error)
	QueryAllModules(startTs, endTs int64) ([]PerfMetric, error)
	DeleteBefore(cutoffTs int64) error
}

type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo {
	return &Repo{db: db}
}

func (r *Repo) UpsertMetric(metric *PerfMetric) error {
	if metric == nil || metric.RequestCount == 0 {
		return nil
	}
	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "dimension"},
			{Name: "name"},
			{Name: "bucket_ts"},
		},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"request_count":    gorm.Expr("perf_metrics.request_count + ?", metric.RequestCount),
			"success_count":    gorm.Expr("perf_metrics.success_count + ?", metric.SuccessCount),
			"error_count":      gorm.Expr("perf_metrics.error_count + ?", metric.ErrorCount),
			"total_latency_ms": gorm.Expr("perf_metrics.total_latency_ms + ?", metric.TotalLatencyMs),
		}),
	}).Create(metric).Error
}

func (r *Repo) QueryMetrics(dimension, name string, startTs, endTs int64) ([]PerfMetric, error) {
	var metrics []PerfMetric
	err := r.db.Model(&PerfMetric{}).
		Where("dimension = ? AND name = ? AND bucket_ts >= ? AND bucket_ts <= ?", dimension, name, startTs, endTs).
		Order("bucket_ts ASC").
		Find(&metrics).Error
	return metrics, err
}

// QueryAllPaths 查询所有路径的聚合 SUM
func (r *Repo) QueryAllPaths(startTs, endTs int64) ([]PerfMetric, error) {
	var results []PerfMetric
	err := r.db.Model(&PerfMetric{}).
		Select("name, SUM(request_count) AS request_count, SUM(success_count) AS success_count, SUM(error_count) AS error_count, SUM(total_latency_ms) AS total_latency_ms").
		Where("dimension = 'path' AND bucket_ts >= ? AND bucket_ts <= ?", startTs, endTs).
		Group("name").
		Having("SUM(request_count) > 0").
		Find(&results).Error
	return results, err
}

// QueryAllModules 查询所有模块的聚合 SUM
func (r *Repo) QueryAllModules(startTs, endTs int64) ([]PerfMetric, error) {
	var results []PerfMetric
	err := r.db.Model(&PerfMetric{}).
		Select("name, SUM(request_count) AS request_count, SUM(success_count) AS success_count, SUM(error_count) AS error_count, SUM(total_latency_ms) AS total_latency_ms").
		Where("dimension = 'module' AND bucket_ts >= ? AND bucket_ts <= ?", startTs, endTs).
		Group("name").
		Having("SUM(request_count) > 0").
		Find(&results).Error
	return results, err
}

// QuerySummaryAll 全量查询（含 bucket_ts 维度，用于计算 recent_success_rates）
func (r *Repo) QuerySummaryAll(startTs, endTs int64) ([]PerfMetric, error) {
	var results []PerfMetric
	err := r.db.Model(&PerfMetric{}).
		Select("dimension, name, bucket_ts, SUM(request_count) AS request_count, SUM(success_count) AS success_count, SUM(error_count) AS error_count, SUM(total_latency_ms) AS total_latency_ms").
		Where("bucket_ts >= ? AND bucket_ts <= ?", startTs, endTs).
		Group("dimension, name, bucket_ts").
		Having("SUM(request_count) > 0").
		Order("bucket_ts ASC").
		Find(&results).Error
	return results, err
}

func (r *Repo) DeleteBefore(cutoffTs int64) error {
	if cutoffTs <= 0 {
		return nil
	}
	return r.db.Where("bucket_ts < ?", cutoffTs).Delete(&PerfMetric{}).Error
}

// ---------- MonitoredPath Repo ----------

func (r *Repo) ListMonitoredPaths() ([]MonitoredPath, error) {
	var paths []MonitoredPath
	err := r.db.Model(&MonitoredPath{}).Order("id ASC").Find(&paths).Error
	return paths, err
}

func (r *Repo) GetMonitoredPath(id int) (*MonitoredPath, error) {
	var mp MonitoredPath
	err := r.db.First(&mp, id).Error
	if err != nil {
		return nil, err
	}
	return &mp, nil
}

func (r *Repo) CreateMonitoredPath(mp *MonitoredPath) error {
	return r.db.Create(mp).Error
}

func (r *Repo) UpdateMonitoredPath(mp *MonitoredPath) error {
	return r.db.Model(&MonitoredPath{}).Where("id = ?", mp.ID).Updates(map[string]interface{}{
		"path":    mp.Path,
		"enabled": mp.Enabled,
		"visible": mp.Visible,
		"note":    mp.Note,
	}).Error
}

func (r *Repo) DeleteMonitoredPath(id int) error {
	return r.db.Delete(&MonitoredPath{}, id).Error
}
