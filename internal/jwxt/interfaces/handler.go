package interfaces

import (
	"github.com/domye/campus/internal/jwxt/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/timeutil"

	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// Handler 教务系统 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建教务系统 HTTP 处理器
func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}


// querySchedule 公共实体课表查询响应：调用 service 并返回结构化结果。
func (h *Handler) querySchedule(c *gin.Context, fn func() ([]application.JwxtScheduleTableItem, error)) {
	items, err := fn()
	if err != nil {
		response.FailUpstream(c, err, "查询失败: "+err.Error())
		return
	}
	response.Success(c, items)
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
		response.FailUpstream(c, err, "查询失败: "+err.Error())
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
		response.FailUpstream(c, err, "查询失败: "+err.Error())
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
		response.FailUpstream(c, err, "查询失败: "+err.Error())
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
		response.FailUpstream(c, err, "查询失败: "+err.Error())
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
		response.FailUpstream(c, err, "查询失败: "+err.Error())
		return
	}

	// 分页
	total, rows := httputil.PaginateSlice(all, httputil.GetPage(c), httputil.GetSize(c))
	response.Success(c, map[string]any{"total": total, "rows": rows})
}

// GetJwxtMySchedule godoc
// @Summary 查询我的课表
// @Description 查询当前账号整个学期的课程表
// @Tags 教务系统
// @Security BearerAuth
// @Param semester query string false "开课学期，如 2024-2025-1"
// @Success 200 {object} response.Response{data=[]application.JwxtClassScheduleResponse}
// @Failure 400 {object} response.Response "参数错误或查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Failure 500 {object} response.Response "解析数据失败"
// @Router /jwxt/course [get]
func (h *Handler) GetJwxtMySchedule(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req application.JwxtClassScheduleRequest
	if !httputil.BindQuery(c, &req) {
		return
	}
	allList, err := h.svc.GetJwxtMySchedule(c.Request.Context(), userID, req)
	if err != nil {
		response.FailUpstream(c, err, "查询失败: "+err.Error())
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
		response.FailUpstream(c, err, "查询失败: "+err.Error())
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
	if semester == "" {
		semester = timeutil.GetCurrentSemester()
	}
	result, err := h.svc.QueryJwxtAppGrade(c.Request.Context(), userID, semester)
	if err != nil {
		response.FailUpstream(c, err, "查询失败: "+err.Error())
		return
	}
	response.Success(c, result)
}

// GetJwxtClassScheduleQuery godoc
// @Summary 查询班级课表
// @Description 查询指定班级的课表（公共查询，需绑定教务系统账号）
// @Tags 教务系统
// @Security BearerAuth
// @Param semester query string true "学年学期，如 2024-2025-1"
// @Param department query string true "上课院系编码，如 10"
// @Param grade query string true "上课年级，如 2024"
// @Param major query string true "上课专业编码，如 1004"
// @Param class_name query string true "班级名称，如 242"
// @Param week_from query string false "起始周次（空=不限）"
// @Param week_to query string false "结束周次（空=不限）"
// @Param weekday_from query string false "起始星期（1=一, 7=日）"
// @Param weekday_to query string false "结束星期"
// @Param section_from query string false "起始节次（01-12）"
// @Param section_to query string false "结束节次"
// @Success 200 {object} response.Response{data=[]application.JwxtScheduleTableItem}
// @Failure 400 {object} response.Response "参数错误或查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Failure 500 {object} response.Response "解析数据失败"
// @Router /jwxt/class-schedule [get]
func (h *Handler) GetJwxtClassScheduleQuery(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req application.JwxtClassScheduleQueryRequest
	if !httputil.BindQuery(c, &req) {
		return
	}
	if req.Semester == "" || req.Department == "" || req.Grade == "" || req.Major == "" || req.ClassName == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "参数不完整，需要 semester、department、grade、major、class_name"))
		return
	}

	h.querySchedule(c, func() ([]application.JwxtScheduleTableItem, error) {
		return h.svc.GetJwxtClassScheduleQuery(c.Request.Context(), userID, req)
	})
}

// GetJwxtTeacherScheduleQuery godoc
// @Summary 查询教师课表
// @Description 查询指定教师的课表
// @Tags 教务系统
// @Security BearerAuth
// @Param semester query string true "学年学期，如 2024-2025-1"
// @Param department query string false "上课院系编码"
// @Param teacher_name query string true "教师姓名"
// @Param teacher_title query string false "教师职称编码"
// @Success 200 {object} response.Response{data=[]application.JwxtScheduleTableItem}
// @Failure 400 {object} response.Response "查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /jwxt/teacher-schedule [get]
func (h *Handler) GetJwxtTeacherScheduleQuery(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req application.JwxtTeacherScheduleQueryRequest
	if !httputil.BindQuery(c, &req) {
		return
	}
	if req.Semester == "" || req.TeacherName == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "参数不完整，需要 semester、teacher_name"))
		return
	}

	h.querySchedule(c, func() ([]application.JwxtScheduleTableItem, error) {
		return h.svc.GetJwxtTeacherScheduleQuery(c.Request.Context(), userID, req)
	})
}

// GetJwxtClassroomScheduleQuery godoc
// @Summary 查询教室课表
// @Description 查询指定教室的课表
// @Tags 教务系统
// @Security BearerAuth
// @Param semester query string true "学年学期，如 2024-2025-1"
// @Param department query string false "上课院系编码"
// @Param campus_id query string true "校区ID"
// @Param building_id query string false "教学楼ID"
// @Success 200 {object} response.Response{data=[]application.JwxtScheduleTableItem}
// @Failure 400 {object} response.Response "查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /jwxt/classroom-schedule [get]
func (h *Handler) GetJwxtClassroomScheduleQuery(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req application.JwxtClassroomScheduleQueryRequest
	if !httputil.BindQuery(c, &req) {
		return
	}
	if req.Semester == "" || req.CampusID == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "参数不完整，需要 semester、campus_id"))
		return
	}

	h.querySchedule(c, func() ([]application.JwxtScheduleTableItem, error) {
		return h.svc.GetJwxtClassroomScheduleQuery(c.Request.Context(), userID, req)
	})
}

// GetJwxtCourseScheduleQuery godoc
// @Summary 查询课程课表
// @Description 查询指定课程的课表
// @Tags 教务系统
// @Security BearerAuth
// @Param semester query string true "学年学期，如 2024-2025-1"
// @Param course_dept query string false "开课院系编码"
// @Param course_major query string false "授课院系编码"
// @Param course_nature query string false "课程性质（必修/限选/任选/公选）"
// @Param course_name query string true "课程名称"
// @Success 200 {object} response.Response{data=[]application.JwxtScheduleTableItem}
// @Failure 400 {object} response.Response "查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /jwxt/course-schedule [get]
func (h *Handler) GetJwxtCourseScheduleQuery(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req application.JwxtCourseScheduleQueryRequest
	if !httputil.BindQuery(c, &req) {
		return
	}
	if req.Semester == "" || req.CourseName == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "参数不完整，需要 semester、course_name"))
		return
	}

	h.querySchedule(c, func() ([]application.JwxtScheduleTableItem, error) {
		return h.svc.GetJwxtCourseScheduleQuery(c.Request.Context(), userID, req)
	})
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
	if semester == "" {
		semester = timeutil.GetCurrentSemester()
	}
	result, err := h.svc.QueryJwxtAppSchedule(c.Request.Context(), userID, semester)
	if err != nil {
		response.FailUpstream(c, err, "查询失败: "+err.Error())
		return
	}
	response.Success(c, result)
}

// GetJwxtAppIdleClassroom godoc
// @Summary 查询空教室(jwxtapp)
// @Description 通过智慧教务 jwxtapp JSON 通道查询空教室
// @Tags 教务系统
// @Security BearerAuth
// @Param date query string true "日期，如 2026-06-20"
// @Param nodeId query string true "时间节点ID"
// @Param buildingId query string true "楼栋ID"
// @Param campusId query string true "校区ID"
// @Param jslx query string false "教室类型"
// @Success 200 {object} response.Response{data=[]application.JwxtAppIdleClassroom}
// @Failure 400 {object} response.Response "参数错误或查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /jwxt/app/idle-classroom [get]
func (h *Handler) GetJwxtAppIdleClassroom(c *gin.Context) {
	userID := middleware.GetUserID(c)

	params := make(map[string]string)
	for _, key := range []string{"date", "nodeId", "buildingId", "campusId", "jslx"} {
		if v := c.Query(key); v != "" {
			params[key] = v
		}
	}

	result, err := h.svc.QueryJwxtAppIdleClassroom(c.Request.Context(), userID, params)
	if err != nil {
		response.FailUpstream(c, err, "查询失败: "+err.Error())
		return
	}
	response.Success(c, result)
}

// GetJwxtIdleClassroom godoc
// @Summary 查询空教室
// @Description 根据日期和节次，查询指定校区教学楼的空教室
// @Tags 教务系统
// @Security BearerAuth
// @Param campus_id query string true "校区ID"
// @Param building_id query string true "教学楼ID"
// @Param date query string true "日期，如 2026-09-01"
// @Param section query string true "节次，如 0102、0304、0506、0708、091011、12"
// @Success 200 {object} response.Response{data=[]application.IdleClassroomResponse}
// @Failure 400 {object} response.Response "参数错误或查询失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /jwxt/idle-classroom [get]
func (h *Handler) GetJwxtIdleClassroom(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req application.IdleClassroomRequest
	if !httputil.BindQuery(c, &req) {
		return
	}
	if req.CampusID == "" || req.BuildingID == "" || req.Date == "" || req.Section == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "参数不完整，需要 campus_id、building_id、date、section"))
		return
	}

	result, err := h.svc.GetJwxtIdleClassroom(c.Request.Context(), userID, req)
	if err != nil {
		response.FailUpstream(c, err, "查询失败: "+err.Error())
		return
	}
	response.Success(c, result)
}


