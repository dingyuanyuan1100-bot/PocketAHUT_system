package controller

import (
	"fmt"

	"github.com/domye/campus/common"
	"github.com/domye/campus/service"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

type StatsHandler struct {
	svc *service.StatsService
}

func NewStatsHandler(svc *service.StatsService) *StatsHandler {
	return &StatsHandler{svc: svc}
}

// GetSummary godoc
// @Summary 监控概览
// @Description 获取今日请求量、活跃用户数、IP数、小时分布、Top接口/IP排行
// @Tags 监控统计
// @Security AdminAuth
// @Success 200 {object} common.Response{data=types.SummaryResponse}
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/stats/summary [get]
func (h *StatsHandler) GetSummary(c *gin.Context) {
	resp, err := h.svc.GetSummary(c.Request.Context())
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, resp)
}

// GetUsers godoc
// @Summary 用户请求统计
// @Description 按用户维度统计今日请求量
// @Tags 监控统计
// @Security AdminAuth
// @Param page query int false "页码（默认1）"
// @Param size query int false "每页条数（默认20，最大100）"
// @Success 200 {object} common.Response{data=types.PaginatedResponse{rows=[]types.UserStatsRow}}
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/stats/users [get]
func (h *StatsHandler) GetUsers(c *gin.Context) {
	page := getPage(c)
	size := getSize(c)
	resp, err := h.svc.GetUsers(c.Request.Context(), page, size)
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, resp)
}

// GetIPs godoc
// @Summary IP 请求统计
// @Description 按 IP 维度统计今日请求量
// @Tags 监控统计
// @Security AdminAuth
// @Param page query int false "页码（默认1）"
// @Param size query int false "每页条数（默认20，最大100）"
// @Success 200 {object} common.Response{data=types.PaginatedResponse{rows=[]types.IPStatsRow}}
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/stats/ips [get]
func (h *StatsHandler) GetIPs(c *gin.Context) {
	page := getPage(c)
	size := getSize(c)
	resp, err := h.svc.GetIPs(c.Request.Context(), page, size)
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, resp)
}

// GetHotIPs godoc
// @Summary 高频 IP 检测
// @Description 检测请求频率异常的 IP（基于 Redis 实时排行，超过平均值的 3 倍标记为高）
// @Tags 监控统计
// @Security AdminAuth
// @Success 200 {object} common.Response{data=[]types.HotIPRow}
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/stats/hot-ips [get]
func (h *StatsHandler) GetHotIPs(c *gin.Context) {
	resp, err := h.svc.GetHotIPs(c.Request.Context())
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, resp)
}

// GetLoginLogs godoc
// @Summary 登录日志
// @Description 查询用户登录记录（支持筛选和分页）
// @Tags 监控统计
// @Security AdminAuth
// @Param page query int false "页码（默认1）"
// @Param size query int false "每页条数（默认20，最大100）"
// @Param user_id query string false "用户ID"
// @Param type query int false "登录类型：1-密码 2-微信 3-注册 4-VPN 5-教务 6-晚寝"
// @Param success query int false "状态：1-成功 0-失败"
// @Param start_date query string false "开始日期 (2006-01-02)"
// @Param end_date query string false "结束日期 (2006-01-02)"
// @Success 200 {object} common.Response{data=types.PaginatedResponse{rows=[]types.LoginLogRow}}
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/stats/login-logs [get]
func (h *StatsHandler) GetLoginLogs(c *gin.Context) {
	var q types.LoginLogQuery
	q.Page = getPage(c)
	q.Size = getSize(c)
	q.UserID = c.Query("user_id")
	q.Type = parseIntQuery(c.Query("type"))
	q.StartDate = c.Query("start_date")
	q.EndDate = c.Query("end_date")

	successStr := c.Query("success")
	switch successStr {
	case "1", "true":
		v := 1
		q.Success = &v
	case "0", "false":
		v := 0
		q.Success = &v
	}

	resp, err := h.svc.GetLoginLogs(c.Request.Context(), &q)
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, resp)
}

// GetOperationLogs godoc
// @Summary 操作日志
// @Description 查询用户操作记录（支持筛选和分页）
// @Tags 监控统计
// @Security AdminAuth
// @Param page query int false "页码（默认1）"
// @Param size query int false "每页条数（默认20，最大100）"
// @Param user_id query string false "用户ID"
// @Param action query string false "操作标识（如 GET_jwxt_grades、bind、sign）"
// @Param type query int false "子系统类型：1-用户 2-晚寝 3-教务 4-VPN 5-电费 6-空教室 7-洗衣 8-新闻"
// @Param success query int false "状态：1-成功 0-失败"
// @Param start_date query string false "开始日期 (2006-01-02)"
// @Param end_date query string false "结束日期 (2006-01-02)"
// @Success 200 {object} common.Response{data=types.PaginatedResponse{rows=[]types.OperationLogRow}}
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/stats/operation-logs [get]
func (h *StatsHandler) GetOperationLogs(c *gin.Context) {
	var q types.OperationLogQuery
	q.Page = getPage(c)
	q.Size = getSize(c)
	q.UserID = c.Query("user_id")
	q.Action = c.Query("action")
	q.Type = parseIntQuery(c.Query("type"))
	q.StartDate = c.Query("start_date")
	q.EndDate = c.Query("end_date")

	successStr := c.Query("success")
	switch successStr {
	case "1", "true":
		v := 1
		q.Success = &v
	case "0", "false":
		v := 0
		q.Success = &v
	}

	resp, err := h.svc.GetOperationLogs(c.Request.Context(), &q)
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, resp)
}

// ---------- 辅助函数 ----------

func getPage(c *gin.Context) int {
	page := 1
	if v := c.Query("page"); v != "" {
		if p, err := parseInt(v); err == nil && p > 0 {
			page = p
		}
	}
	return page
}

func getSize(c *gin.Context) int {
	size := 20
	if v := c.Query("size"); v != "" {
		if s, err := parseInt(v); err == nil && s > 0 && s <= 500 {
			size = s
		}
	}
	return size
}

func parseIntQuery(v string) int {
	if v == "" {
		return 0
	}
	n, err := parseInt(v)
	if err != nil {
		return 0
	}
	return n
}

func parseInt(s string) (int, error) {
	n := 0
	for _, c := range s {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		} else {
			return 0, fmt.Errorf("invalid int: %s", s)
		}
	}
	return n, nil
}
