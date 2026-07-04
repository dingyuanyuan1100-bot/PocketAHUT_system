package controller

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/service"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

type JwxtHandler struct {
	service *service.JwxtService
}

func NewJwxtHandler(jwxtService *service.JwxtService) *JwxtHandler {
	return &JwxtHandler{service: jwxtService}
}

// GetJwxtTextbooks godoc
// @Summary 查询教材
// @Description 查询教务系统教材确认信息
// @Tags 教务系统
// @Security BearerAuth
// @Param xnxqid query string true "开课学期，如 2025-2026-1"
// @Success 200 {object} common.Response{data=[]types.JwxtTextbookItem}
// @Failure 400 {object} common.Response "参数错误或查询失败"
// @Failure 401 {object} common.Response "未登录"
// @Router /jwxt/textbooks [get]
func (h *JwxtHandler) GetJwxtTextbooks(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.JwxtTextbookRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if req.Xnxqid == "" {
		req.Xnxqid = common.GetCurrentSemester()
	}

	items, err := h.service.GetJwxtTextbooks(c.Request.Context(), userID, req)
	if err != nil {
		common.Fail(c, 400, "查询失败: "+err.Error())
		return
	}

	common.Success(c, items)
}

// GetJwxtGrades godoc
// @Summary 查询成绩
// @Description 查询教务系统成绩（若含未评教则用培养方案数据交叉校验）
// @Tags 教务系统
// @Security BearerAuth
// @Param semester query string false "开课学期，如 2024-2025-1"
// @Param course query string false "课程名称，支持模糊查询"
// @Param type query string false "课程性质，可选值：必修、选修"
// @Success 200 {object} common.Response{data=[]types.JwxtGradeResponse}
// @Failure 400 {object} common.Response "参数错误或查询失败"
// @Failure 401 {object} common.Response "未登录"
// @Failure 500 {object} common.Response "解析数据失败"
// @Router /jwxt/grades [get]
func (h *JwxtHandler) GetJwxtGrades(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.JwxtGradeQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	grades, err := h.service.GetJwxtGradesWithPlan(c.Request.Context(), userID, req)
	if err != nil {
		common.Fail(c, 400, "查询失败: "+err.Error())
		return
	}

	common.Success(c, grades)
}

// GetJwxtGradeDetail godoc
// @Summary 查询成绩明细
// @Description 查询某门课程的平时分、期末成绩等明细
// @Tags 教务系统
// @Security BearerAuth
// @Param jx0404id query string true "教学任务ID"
// @Param cj0708id query string true "成绩记录ID"
// @Param zcj query string true "总成绩"
// @Success 200 {object} common.Response{data=types.JwxtGradeDetailResponse}
// @Failure 400 {object} common.Response "参数错误或查询失败"
// @Failure 401 {object} common.Response "未登录"
// @Router /jwxt/grades/detail [get]
func (h *JwxtHandler) GetJwxtGradeDetail(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.JwxtGradeDetailRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if req.Jx0404id == "" || req.Cj0708id == "" || req.Zcj == "" {
		common.Fail(c, 400, "参数不完整，需要 jx0404id、cj0708id、zcj")
		return
	}

	detail, err := h.service.GetJwxtGradeDetail(userID, req)
	if err != nil {
		common.Fail(c, 400, "查询失败: "+err.Error())
		return
	}

	common.Success(c, detail)
}

// GetJwxtExamSchedule godoc
// @Summary 查询考试安排
// @Description 查询教务系统考试安排
// @Tags 教务系统
// @Security BearerAuth
// @Param semester query string false "开课学期，如 2024-2025-1"
// @Success 200 {object} common.Response{data=[]types.JwxtExamScheduleResponse}
// @Failure 400 {object} common.Response "参数错误或查询失败"
// @Failure 401 {object} common.Response "未登录"
// @Router /jwxt/exam [get]
func (h *JwxtHandler) GetJwxtExamSchedule(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.JwxtExamScheduleRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	grade, err := h.service.GetJwxtExamSchedule(c.Request.Context(), userID, req)
	if err != nil {
		common.Fail(c, 400, "查询失败: "+err.Error())
		return
	}
	common.Success(c, grade)
}

// GetJwxtWeeklySchedule godoc
// @Summary 按日期查询周课表
// @Description 根据日期查询该周每天的所有课程安排
// @Tags 教务系统
// @Security BearerAuth
// @Param rq query string false "日期，如 2026-06-11（默认今天）"
// @Success 200 {object} common.Response{data=[]types.JwxtCourseItem}
// @Failure 400 {object} common.Response "参数错误或查询失败"
// @Failure 401 {object} common.Response "未登录"
// @Router /jwxt/weekly [get]
// func (h *JwxtHandler) GetJwxtWeeklySchedule(c *gin.Context) {
// 	userID := middleware.GetUserID(c)
// 	if userID == "" {
// 		common.FailUnauthorized(c, "未登录")
// 		return
// 	}

// 	var req types.JwxtWeeklyScheduleRequest
// 	if err := c.ShouldBindQuery(&req); err != nil {
// 		common.Fail(c, 400, "参数错误: "+err.Error())
// 		return
// 	}

// 	// 默认取今天
// 	if req.Rq == "" {
// 		req.Rq = time.Now().Format("2006-01-02")
// 	}

// 	courses, err := h.service.GetJwxtWeeklySchedule(c.Request.Context(), userID, req)
// 	if err != nil {
// 		common.Fail(c, 400, "查询失败: "+err.Error())
// 		return
// 	}

// 	common.Success(c, courses)
// }

// GetJwxtDailySchedule godoc
// @Summary 查询当日课表
// @Description 根据日期查询当天的课程安排
// @Tags 教务系统
// @Security BearerAuth
// @Param rq query string true "日期，如 2026-06-11"
// @Success 200 {object} common.Response{data=[]types.JwxtCourseItem}
// @Failure 400 {object} common.Response "参数错误或查询失败"
// @Failure 401 {object} common.Response "未登录"
// @Router /jwxt/daily [get]
// func (h *JwxtHandler) GetJwxtDailySchedule(c *gin.Context) {
// 	userID := middleware.GetUserID(c)
// 	if userID == "" {
// 		common.FailUnauthorized(c, "未登录")
// 		return
// 	}

// 	var req types.JwxtWeeklyScheduleRequest
// 	if err := c.ShouldBindQuery(&req); err != nil {
// 		common.Fail(c, 400, "参数错误: "+err.Error())
// 		return
// 	}
// 	if req.Rq == "" {
// 		common.Fail(c, 400, "缺少日期参数 rq")
// 		return
// 	}

// 	courses, err := h.service.GetJwxtDailySchedule(c.Request.Context(), userID, req)
// 	if err != nil {
// 		common.Fail(c, 400, "查询失败: "+err.Error())
// 		return
// 	}

// 	common.Success(c, courses)
// }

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
// @Success 200 {object} common.Response{data=map[string]any}
// @Failure 400 {object} common.Response "查询失败"
// @Failure 401 {object} common.Response "未登录"
// @Router /jwxt/training-plan [get]
func (h *JwxtHandler) GetJwxtTrainingPlan(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var filter types.JwxtTrainingPlanFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	all, err := h.service.GetJwxtTrainingPlan(c.Request.Context(), userID, filter)
	if err != nil {
		common.Fail(c, 400, "查询失败: "+err.Error())
		return
	}

	// 分页
	page := getPage(c)
	size := getSize(c)
	total := len(all)
	start := (page - 1) * size
	if start >= total {
		common.Success(c, map[string]any{"total": total, "rows": []types.JwxtTrainingPlanItem{}})
		return
	}
	end := start + size
	if end > total {
		end = total
	}

	common.Success(c, map[string]any{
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
// @Success 200 {object} common.Response{data=[]types.JwxtClassScheduleResponse}
// @Failure 400 {object} common.Response "参数错误或查询失败"
// @Failure 401 {object} common.Response "未登录"
// @Failure 500 {object} common.Response "解析数据失败"
// @Router /jwxt/course [get]
func (h *JwxtHandler) GetJwxtClassSchedule(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.JwxtClassScheduleRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	html, err := h.service.GetJwxtClassSchedule(userID, req)
	if err != nil {
		common.Fail(c, 400, "查询失败: "+err.Error())
		return
	}
	allList, err := common.ParseClassSchedule(html)
	if err != nil {
		common.Fail(c, 500, "解析课表数据失败")
		return
	}
	common.Success(c, allList)
}
