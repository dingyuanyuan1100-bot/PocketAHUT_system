package interfaces

import (
	"github.com/domye/campus/internal/jwxt/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/response"
	"github.com/domye/campus/pkg/timeutil"
	"github.com/gin-gonic/gin"
)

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
		response.FailUpstream(c, err, "查询失败")
		return
	}
	response.Success(c, allList)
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
	if req.Semester == "" || req.ClassName == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "参数不完整，需要 semester、class_name"))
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
		response.FailUpstream(c, err, "查询失败")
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
		response.FailUpstream(c, err, "查询失败")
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
		response.FailUpstream(c, err, "查询失败")
		return
	}
	response.Success(c, result)
}
