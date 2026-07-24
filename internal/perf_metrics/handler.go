package perfmetrics

import (
	"context"
	"strconv"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	"github.com/domye/campus/pkg/response"
	"github.com/domye/campus/router"
	perfdb "github.com/domye/campus/storage/database/perf_metrics"
	perfredis "github.com/domye/campus/storage/redis/perf_metrics"
	"github.com/gin-gonic/gin"
)

// Handler perf_metrics HTTP 处理器
type Handler struct {
	dbRepo    *perfdb.Repo
	redisRepo *perfredis.Repo
	cfg       config.PerfMetricsConfig
}

// Provide 装配 perf_metrics 模块并注册路由，同时启动后台 flush/retention 协程。
// adminAuth 由 DI 层传入（middleware.AdminAuth），避免 perfmetrics 直接依赖 middleware 包造成循环导入。
func Provide(shutdown chan struct{}, cfg config.PerfMetricsConfig, dbRepo *perfdb.Repo, redisRepo *perfredis.Repo, adminAuth gin.HandlerFunc) []router.Registrant {
	Init(int64(cfg.BucketMinutes) * 60)

	h := &Handler{
		dbRepo:    dbRepo,
		redisRepo: redisRepo,
		cfg:       cfg,
	}

	var regs []router.Registrant
	regs = append(regs, registerAdminRoutes(h, adminAuth))

	if cfg.Enabled {
		if cfg.FlushInterval > 0 {
			common.Go(func() { h.startFlushWorker(shutdown) })
		}
		if cfg.RetentionDays > 0 {
			common.Go(func() { h.startRetentionWorker(shutdown) })
		}
	}

	return regs
}

// registerAdminRoutes 注册 /admin/perf-metrics/* 路由
func registerAdminRoutes(h *Handler, adminAuth gin.HandlerFunc) router.Registrant {
	return func(r gin.IRouter) {
		admin := r.Group("/admin/perf-metrics")
		admin.Use(adminAuth)

		admin.GET("/summary", h.getSummary)
		admin.GET("/detail", h.getDetail)
		admin.GET("/paths", h.listPaths)
		admin.POST("/paths", h.createPath)
		admin.PUT("/paths/:id", h.updatePath)
		admin.DELETE("/paths/:id", h.deletePath)
	}
}

// ---------- HTTP Handlers ----------

func (h *Handler) getSummary(c *gin.Context) {
	monitoredPaths, err := h.dbRepo.ListMonitoredPaths()
	if err != nil {
		response.Fail(c, 500, "查询受控路径失败: "+err.Error())
		return
	}
	resp, err := QuerySummary(c.Request.Context(), h.dbRepo, h.redisRepo, monitoredPaths)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, resp)
}

func (h *Handler) getDetail(c *gin.Context) {
	name := c.Query("name")
	dimension := c.Query("dimension")
	if name == "" || dimension == "" {
		response.Fail(c, 400, "缺少查询参数 name 或 dimension")
		return
	}
	hours, _ := strconv.Atoi(c.DefaultQuery("hours", "24"))

	monitoredPaths, err := h.dbRepo.ListMonitoredPaths()
	if err != nil {
		response.Fail(c, 500, "查询受控路径失败: "+err.Error())
		return
	}

	resp, err := QueryDetail(c.Request.Context(), h.dbRepo, h.redisRepo, name, dimension, hours, monitoredPaths)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, resp)
}

func (h *Handler) listPaths(c *gin.Context) {
	paths, err := h.dbRepo.ListMonitoredPaths()
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	items := make([]MonitoredPathItem, 0, len(paths))
	for _, p := range paths {
		items = append(items, MonitoredPathItem{
			ID:      p.ID,
			Path:    p.Path,
			Enabled: p.Enabled,
			Visible: p.Visible,
			Note:    p.Note,
		})
	}
	response.Success(c, items)
}

func (h *Handler) createPath(c *gin.Context) {
	var input MonitoredPathInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Fail(c, 400, "请求参数错误: "+err.Error())
		return
	}
	mp := &perfdb.MonitoredPath{
		Path:    input.Path,
		Enabled: true,
		Visible: true,
	}
	if input.Enabled != nil {
		mp.Enabled = *input.Enabled
	}
	if input.Visible != nil {
		mp.Visible = *input.Visible
	}
	mp.Note = input.Note

	if err := h.dbRepo.CreateMonitoredPath(mp); err != nil {
		response.Fail(c, 500, "创建受控路径失败: "+err.Error())
		return
	}
	response.Success(c, MonitoredPathItem{
		ID:      mp.ID,
		Path:    mp.Path,
		Enabled: mp.Enabled,
		Visible: mp.Visible,
		Note:    mp.Note,
	})
}

func (h *Handler) updatePath(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Fail(c, 400, "无效的 ID")
		return
	}
	existing, err := h.dbRepo.GetMonitoredPath(id)
	if err != nil {
		response.Fail(c, 404, "受控路径不存在")
		return
	}

	var input MonitoredPathInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Fail(c, 400, "请求参数错误: "+err.Error())
		return
	}
	if input.Path != "" {
		existing.Path = input.Path
	}
	if input.Enabled != nil {
		existing.Enabled = *input.Enabled
	}
	if input.Visible != nil {
		existing.Visible = *input.Visible
	}
	existing.Note = input.Note

	if err := h.dbRepo.UpdateMonitoredPath(existing); err != nil {
		response.Fail(c, 500, "更新受控路径失败: "+err.Error())
		return
	}
	response.Success(c, MonitoredPathItem{
		ID:      existing.ID,
		Path:    existing.Path,
		Enabled: existing.Enabled,
		Visible: existing.Visible,
		Note:    existing.Note,
	})
}

func (h *Handler) deletePath(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Fail(c, 400, "无效的 ID")
		return
	}
	if err := h.dbRepo.DeleteMonitoredPath(id); err != nil {
		response.Fail(c, 500, "删除受控路径失败: "+err.Error())
		return
	}
	response.Success(c, nil)
}

// ---------- 后台 Worker ----------

func (h *Handler) startFlushWorker(shutdown <-chan struct{}) {
	interval := time.Duration(h.cfg.FlushInterval) * time.Minute
	if interval <= 0 {
		interval = 5 * time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			h.flushOnce()
		case <-shutdown:
			h.flushOnce()
			return
		}
	}
}

func (h *Handler) flushOnce() {
	ctx := context.Background()
	keys, err := h.redisRepo.ScanBucketKeys(ctx)
	if err != nil {
		return
	}
	for _, ref := range keys {
		rc, err := h.redisRepo.GetBucket(ctx, ref.Dimension, ref.Name, ref.BucketTs)
		if err != nil || rc == nil || rc.RequestCount == 0 {
			continue
		}
		metric := &perfdb.PerfMetric{
			Dimension:      ref.Dimension,
			Name:           ref.Name,
			BucketTs:       ref.BucketTs,
			RequestCount:   rc.RequestCount,
			SuccessCount:   rc.SuccessCount,
			ErrorCount:     rc.ErrorCount,
			TotalLatencyMs: rc.TotalLatencyMs,
		}
		if err := h.dbRepo.UpsertMetric(metric); err != nil {
			continue
		}
		_ = h.redisRepo.DeleteKey(ctx, ref.Dimension, ref.Name, ref.BucketTs)
	}
}

func (h *Handler) startRetentionWorker(shutdown <-chan struct{}) {
	const checkInterval = 1 * time.Hour
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			cutoff := time.Now().Unix() - int64(h.cfg.RetentionDays)*86400
			_ = h.dbRepo.DeleteBefore(cutoff)
		case <-shutdown:
			return
		}
	}
}
