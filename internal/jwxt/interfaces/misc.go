package interfaces

import (
	"github.com/domye/campus/internal/jwxt/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/response"
	"github.com/domye/campus/pkg/timeutil"
	"github.com/gin-gonic/gin"
)

// GetJwxtTextbooks godoc
// @Summary 查询教材
// @Description 查询教务系统教材确认信息
// @Tags 教务系统
// @Security BearerAuth
// @Param xnxqid query string true "开课学期，如 2025-2026-1"
// @Success 200 {object} response.Response{data=[]application.JwxtTextbookItem}
// @Failure 400 {object} response.Response "参数错误或查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /jwxt/textbooks [get]
func (h *Handler) GetJwxtTextbooks(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req application.JwxtTextbookRequest
	if !httputil.BindQuery(c, &req) {
		return
	}
	if req.Xnxqid == "" {
		req.Xnxqid = timeutil.GetCurrentSemester()
	}

	items, err := h.svc.GetJwxtTextbooks(c.Request.Context(), userID, req)
	if err != nil {
		response.FailUpstream(c, err, "查询失败")
		return
	}

	response.Success(c, items)
}

// GetJwxtTrainingPlan godoc
// @Summary 查询培养方案
// @Description 查询教务系统培养方案，支持按课程体系/属性/名称/学期筛选与分页
// @Tags 教务系统
// @Security BearerAuth
// @Param course_system query string false "课程体系"
// @Param course_attr query string false "课程属性（必修/选修）"
// @Param course_name query string false "课程名称（模糊搜索）"
// @Param semester query string false "开设学期"
// @Param page query int false "页码（默认 1）"
// @Param size query int false "每页条数（默认 20，最大 100）"
// @Success 200 {object} response.Response{data=map[string]any}
// @Failure 400 {object} response.Response "查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /jwxt/training-plan [get]
func (h *Handler) GetJwxtTrainingPlan(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var filter application.JwxtTrainingPlanFilter
	if !httputil.BindQuery(c, &filter) {
		return
	}

	all, err := h.svc.GetJwxtTrainingPlan(c.Request.Context(), userID, filter)
	if err != nil {
		response.FailUpstream(c, err, "查询失败")
		return
	}

	// 分页
	total, rows := httputil.PaginateSlice(all, httputil.GetPage(c), httputil.GetSize(c))
	response.Success(c, map[string]any{"total": total, "rows": rows})
}

// GetJwxtRankingProof godoc
// @Summary 查询成绩排名证明
// @Description 从教务系统获取成绩排名证明 PDF 并解析为结构化 JSON（缓存 4 小时）
// @Tags 教务系统
// @Security BearerAuth
// @Param dyz query string false "打印纸张类型，默认 0"
// @Success 200 {object} response.Response{data=application.JwxtRankingProofResponse}
// @Failure 400 {object} response.Response "参数错误或查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /jwxt/ranking [get]
func (h *Handler) GetJwxtRankingProof(c *gin.Context) {
	userID := middleware.GetUserID(c)

	dyz := c.DefaultQuery("dyz", "0")

	result, err := h.svc.GetJwxtRankingProof(c.Request.Context(), userID, dyz)
	if err != nil {
		response.FailUpstream(c, err, "查询失败")
		return
	}

	response.Success(c, result)
}
