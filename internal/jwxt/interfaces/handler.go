package interfaces

import (
	"context"
	"errors"

	"github.com/domye/campus/internal/jwxt/application"
	"github.com/domye/campus/internal/jwxt/infrastructure/parser"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/timeutil"

	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// ServiceInterface 教务系统业务接口，便于测试 mock
type ServiceInterface interface {
	BindJwxt(ctx context.Context, userID, sysUserAccount, password string) (*application.JwxtBindResponse, error)
	GetJwxtTextbooks(ctx context.Context, userID string, params application.JwxtTextbookRequest) ([]application.JwxtTextbookItem, error)
	GetJwxtGradesWithPlan(ctx context.Context, userID string, params application.JwxtGradeQueryRequest) ([]application.JwxtGradeResponse, error)
	GetJwxtGradeDetail(ctx context.Context, userID string, params application.JwxtGradeDetailRequest) (*application.JwxtGradeDetailResponse, error)
	GetJwxtExamSchedule(ctx context.Context, userID string, params application.JwxtExamScheduleRequest) ([]application.JwxtExamScheduleResponse, error)
	GetJwxtTrainingPlan(ctx context.Context, userID string, filter application.JwxtTrainingPlanFilter) ([]application.JwxtTrainingPlanItem, error)
	GetJwxtClassSchedule(ctx context.Context, userID string, params application.JwxtClassScheduleRequest) ([]byte, error)
	GetJwxtRankingProof(ctx context.Context, userID string, dyz string) (*application.JwxtRankingProofResponse, error)
	// jwxtapp 智慧教务 JSON 通道
	QueryJwxtAppCurrentTerm(ctx context.Context, userID string) (*application.JwxtAppTerm, error)
	QueryJwxtAppGrade(ctx context.Context, userID, semester string) (*application.JwxtAppGradeResult, error)
	QueryJwxtAppSchedule(ctx context.Context, userID, semester string) ([]application.JwxtAppCourse, error)
}

// Handler 教务系统 HTTP 处理器
type Handler struct {
	svc ServiceInterface
}

// NewHandler 创建教务系统 HTTP 处理器
func NewHandler(svc ServiceInterface) *Handler {
	return &Handler{svc: svc}
}

// failJwxt 教务系统统一错误响应
// 如果 err 已经是 AppError，直接透传以保留具体错误码；否则包装为 ErrCodeUpstreamError
func failJwxt(c *gin.Context, err error) {
	var appErr *apperror.AppError
	if errors.As(err, &appErr) {
		response.FailWithError(c, appErr)
		return
	}
	response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUpstreamError, "查询失败: "+err.Error()))
}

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
		failJwxt(c, err)
		return
	}

	response.Success(c, items)
}

// GetJwxtGrades godoc
// @Summary 查询成绩
// @Description 查询教务系统成绩（若含未评教则用培养方案数据交叉校验）
// @Tags 教务系统
// @Security BearerAuth
// @Param semester query string false "开课学期，如 2024-2025-1"
// @Param course query string false "课程名称，支持模糊查询"
// @Param type query string false "课程性质，可选值：必修、选修"
// @Success 200 {object} response.Response{data=[]application.JwxtGradeResponse}
// @Failure 400 {object} response.Response "参数错误或查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Failure 500 {object} response.Response "解析数据失败"
// @Router /jwxt/grades [get]
func (h *Handler) GetJwxtGrades(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req application.JwxtGradeQueryRequest
	if !httputil.BindQuery(c, &req) {
		return
	}

	grades, err := h.svc.GetJwxtGradesWithPlan(c.Request.Context(), userID, req)
	if err != nil {
		failJwxt(c, err)
		return
	}

	response.Success(c, grades)
}

// GetJwxtGradeDetail godoc
// @Summary 查询成绩明细
// @Description 查询某门课程的平时分、期末成绩等明细
// @Tags 教务系统
// @Security BearerAuth
// @Param jx0404id query string true "教学任务ID"
// @Param cj0708id query string true "成绩记录ID"
// @Param zcj query string true "总成绩"
// @Success 200 {object} response.Response{data=application.JwxtGradeDetailResponse}
// @Failure 400 {object} response.Response "参数错误或查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /jwxt/grades/detail [get]
func (h *Handler) GetJwxtGradeDetail(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req application.JwxtGradeDetailRequest
	if !httputil.BindQuery(c, &req) {
		return
	}
	if req.Jx0404id == "" || req.Cj0708id == "" || req.Zcj == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "参数不完整，需要 jx0404id、cj0708id、zcj"))
		return
	}

	detail, err := h.svc.GetJwxtGradeDetail(c.Request.Context(), userID, req)
	if err != nil {
		failJwxt(c, err)
		return
	}

	response.Success(c, detail)
}

// GetJwxtExamSchedule godoc
// @Summary 查询考试安排
// @Description 查询教务系统考试安排
// @Tags 教务系统
// @Security BearerAuth
// @Param semester query string false "开课学期，如 2024-2025-1"
// @Success 200 {object} response.Response{data=[]application.JwxtExamScheduleResponse}
// @Failure 400 {object} response.Response "参数错误或查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /jwxt/exam [get]
func (h *Handler) GetJwxtExamSchedule(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req application.JwxtExamScheduleRequest
	if !httputil.BindQuery(c, &req) {
		return
	}
	grade, err := h.svc.GetJwxtExamSchedule(c.Request.Context(), userID, req)
	if err != nil {
		failJwxt(c, err)
		return
	}
	response.Success(c, grade)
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
		failJwxt(c, err)
		return
	}

	// 分页
	page := httputil.GetPage(c)
	size := httputil.GetSize(c)
	total := len(all)
	start := (page - 1) * size
	if start >= total {
		response.Success(c, map[string]any{"total": total, "rows": []application.JwxtTrainingPlanItem{}})
		return
	}
	end := start + size
	if end > total {
		end = total
	}

	response.Success(c, map[string]any{
		"total": total,
		"rows":  all[start:end],
	})
}

// GetJwxtClassSchedule godoc
// @Summary 查询课程表
// @Description 查询整个学期的课程表
// @Tags 教务系统
// @Security BearerAuth
// @Param semester query string false "开课学期，如 2024-2025-1"
// @Success 200 {object} response.Response{data=[]application.JwxtClassScheduleResponse}
// @Failure 400 {object} response.Response "参数错误或查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Failure 500 {object} response.Response "解析数据失败"
// @Router /jwxt/course [get]
func (h *Handler) GetJwxtClassSchedule(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req application.JwxtClassScheduleRequest
	if !httputil.BindQuery(c, &req) {
		return
	}
	body, err := h.svc.GetJwxtClassSchedule(c.Request.Context(), userID, req)
	if err != nil {
		failJwxt(c, err)
		return
	}
	allList, err := parser.ParseClassSchedule(body)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, "解析课表数据失败"))
		return
	}
	response.Success(c, allList)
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
		failJwxt(c, err)
		return
	}

	response.Success(c, result)
}

// GetJwxtAppCurrentTerm godoc
// @Summary 获取当前学期(jwxtapp)
// @Description 通过智慧教务 jwxtapp JSON 通道获取当前学期
// @Tags 教务系统
// @Security BearerAuth
// @Success 200 {object} response.Response{data=application.JwxtAppTerm}
// @Failure 400 {object} response.Response "参数错误或查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /jwxt/app/current-term [get]
func (h *Handler) GetJwxtAppCurrentTerm(c *gin.Context) {
	userID := middleware.GetUserID(c)
	result, err := h.svc.QueryJwxtAppCurrentTerm(c.Request.Context(), userID)
	if err != nil {
		failJwxt(c, err)
		return
	}
	response.Success(c, result)
}

// GetJwxtAppGrades godoc
// @Summary 查询学期成绩(jwxtapp JSON)
// @Description 通过智慧教务 jwxtapp JSON 通道查询成绩，semester 为空时使用当前学期
// @Tags 教务系统
// @Security BearerAuth
// @Param semester query string false "开课学期，如 2025-2026-2；为空时使用当前学期"
// @Success 200 {object} response.Response{data=application.JwxtAppGradeResult}
// @Failure 400 {object} response.Response "参数错误或查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /jwxt/app/grades [get]
func (h *Handler) GetJwxtAppGrades(c *gin.Context) {
	userID := middleware.GetUserID(c)
	semester := c.Query("semester")
	result, err := h.svc.QueryJwxtAppGrade(c.Request.Context(), userID, semester)
	if err != nil {
		failJwxt(c, err)
		return
	}
	response.Success(c, result)
}

// GetJwxtAppSchedule godoc
// @Summary 查询课表(jwxtapp JSON)
// @Description 通过智慧教务 jwxtapp JSON 通道查询课程列表，semester 为空时使用当前学期
// @Tags 教务系统
// @Security BearerAuth
// @Param semester query string false "开课学期，如 2026-2027-1；为空时使用当前学期"
// @Success 200 {object} response.Response{data=[]application.JwxtAppCourse}
// @Failure 400 {object} response.Response "参数错误或查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /jwxt/app/course [get]
func (h *Handler) GetJwxtAppSchedule(c *gin.Context) {
	userID := middleware.GetUserID(c)
	semester := c.Query("semester")
	result, err := h.svc.QueryJwxtAppSchedule(c.Request.Context(), userID, semester)
	if err != nil {
		failJwxt(c, err)
		return
	}
	response.Success(c, result)
}
