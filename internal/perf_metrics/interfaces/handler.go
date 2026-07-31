package interfaces

import (
	"strconv"

	"github.com/domye/campus/internal/perf_metrics/application"
	"github.com/domye/campus/internal/perf_metrics/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// 保持 domain 包在 swagger 注释中被解析（swag 按 import 解析类型）
var _ = domain.SummaryResponse{}

type Handler struct {
	svc *application.Service
}

func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

// GetSummary godoc
// @Summary 获取性能监控概览
// @Description 获取全局 KPI 和所有活跃路径/模块的汇总
// @Tags 性能监控
// @Param hours query int false "时间范围（小时），默认 24"
// @Success 200 {object} response.Response{data=domain.SummaryResponse}
// @Router /api/perf-metrics/summary [get]
func (h *Handler) GetSummary(c *gin.Context) {
	resp, err := h.svc.QuerySummary(c.Request.Context())
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeInternal, err.Error(), err))
		return
	}
	response.Success(c, resp)
}

// GetDetail godoc
// @Summary 获取单路径/模块的时序详情
// @Description 获取指定路径或模块的时序桶数据
// @Tags 性能监控
// @Param name query string true "路径名或模块名"
// @Param dimension query string true "维度：path 或 module"
// @Param hours query int false "时间范围（小时），默认 24"
// @Success 200 {object} response.Response{data=domain.DetailResponse}
// @Router /api/perf-metrics/detail [get]
func (h *Handler) GetDetail(c *gin.Context) {
	name := c.Query("name")
	dimension := c.Query("dimension")
	if name == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "name is required"))
		return
	}
	if dimension != "path" && dimension != "module" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "dimension must be 'path' or 'module'"))
		return
	}

	hours := 24
	if raw := c.Query("hours"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			hours = parsed
		}
	}

	resp, err := h.svc.QueryDetail(c.Request.Context(), name, dimension, hours)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeInternal, err.Error(), err))
		return
	}
	response.Success(c, resp)
}

// GetHourlySummary godoc
// @Summary 每小时聚合概览
// @Description 每个监控路径近24h的每小时聚合数据，含 status 标签
// @Tags 性能监控
// @Success 200 {object} response.Response{data=domain.HourlySummaryResponse}
// @Router /api/perf-metrics/hourly [get]
func (h *Handler) GetHourlySummary(c *gin.Context) {
	result, err := h.svc.QueryHourlySummary(c.Request.Context())
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, err.Error()))
		return
	}
	response.Success(c, result)
}

// ---------- Admin 路径管理 ----------

// MonitoredPathInput 创建/更新受控路径请求
type MonitoredPathInput struct {
	Path    string `json:"path" binding:"required"`
	Enabled *bool  `json:"enabled"`
	Visible *bool  `json:"visible"`
	Note    string `json:"note"`
}

// ListPaths 列显所有受控路径
func (h *Handler) ListPaths(c *gin.Context) {
	items, err := h.svc.ListMonitoredPaths()
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeInternal, err.Error(), err))
		return
	}
	response.Success(c, items)
}

// CreatePath 添加受控路径
func (h *Handler) CreatePath(c *gin.Context) {
	var input MonitoredPathInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	enabled := true
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	visible := true
	if input.Visible != nil {
		visible = *input.Visible
	}

	item, err := h.svc.CreateMonitoredPath(input.Path, enabled, visible, input.Note)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeInternal, err.Error(), err))
		return
	}
	response.Success(c, item)
}

// UpdatePath 更新受控路径
func (h *Handler) UpdatePath(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的 id"))
		return
	}

	var input MonitoredPathInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	item, err := h.svc.UpdateMonitoredPath(id, input.Path, input.Enabled, input.Visible, input.Note)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeInternal, err.Error(), err))
		return
	}
	response.Success(c, item)
}

// DeletePath 删除受控路径
func (h *Handler) DeletePath(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的 id"))
		return
	}
	if err := h.svc.DeleteMonitoredPath(id); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeInternal, err.Error(), err))
		return
	}
	response.Success(c, nil)
}
