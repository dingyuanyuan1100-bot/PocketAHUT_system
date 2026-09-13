package interfaces

import (
	"github.com/domye/campus/internal/chaoxing/application"
	"github.com/gin-gonic/gin"

	chaoxingDomain "github.com/domye/campus/internal/chaoxing/domain"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/response"
)

// Handler 学习通 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建学习通处理器
func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

// GetCourses godoc
// @Summary 查询课程列表
// @Description 获取已绑定学习通账号的所有课程列表
// @Tags 学习通
// @Security BearerAuth
// @Success 200 {object} response.Response{data=chaoxingDomain.CoursesResponse}
// @Failure 401 {object} response.Response "未登录"
// @Failure 400 {object} response.Response "未绑定或获取失败"
// @Router /chaoxing/courses [get]
func (h *Handler) GetCourses(c *gin.Context) {
	userID, ok := middleware.MustGetUserID(c)
	if !ok {
		return
	}

	result, err := h.svc.GetCourses(c.Request.Context(), userID)
	if err != nil {
		response.FailUpstream(c, err, "获取课程列表失败")
		return
	}
	// 显式引用 chaoxingDomain.CoursesResponse 以便 swag 解析注释中的类型引用
	var _ *chaoxingDomain.CoursesResponse = result
	response.Success(c, result)
}

// GetWorks godoc
// @Summary 查询全部作业
// @Description 获取已绑定学习通账号的全部课程作业（含已提交和未提交）
// @Tags 学习通
// @Security BearerAuth
// @Success 200 {object} response.Response{data=chaoxingDomain.WorksResponse}
// @Failure 401 {object} response.Response "未登录"
// @Failure 400 {object} response.Response "未绑定或获取失败"
// @Router /chaoxing/works [get]
func (h *Handler) GetWorks(c *gin.Context) {
	userID, ok := middleware.MustGetUserID(c)
	if !ok {
		return
	}

	result, err := h.svc.GetWorks(c.Request.Context(), userID)
	if err != nil {
		response.FailUpstream(c, err, "获取作业列表失败")
		return
	}
	response.Success(c, result)
}

// GetUnfinished godoc
// @Summary 查询未完成作业
// @Description 获取已绑定学习通账号的未完成作业列表（过滤已提交和已批阅）
// @Tags 学习通
// @Security BearerAuth
// @Success 200 {object} response.Response{data=chaoxingDomain.WorksResponse}
// @Failure 401 {object} response.Response "未登录"
// @Failure 400 {object} response.Response "未绑定或获取失败"
// @Router /chaoxing/unfinished [get]
func (h *Handler) GetUnfinished(c *gin.Context) {
	userID, ok := middleware.MustGetUserID(c)
	if !ok {
		return
	}

	result, err := h.svc.GetUnfinishedWorks(c.Request.Context(), userID)
	if err != nil {
		response.FailUpstream(c, err, "获取未完成作业失败")
		return
	}
	response.Success(c, result)
}

// GetCourseWorks godoc
// @Summary 查询指定课程作业
// @Description 获取指定课程的作业列表（含作业 ID，可跳转详情）
// @Tags 学习通
// @Security BearerAuth
// @Param courseId query string true "课程 ID"
// @Param classId query string true "班级 ID"
// @Param cpi query string true "课程个人标识"
// @Success 200 {object} response.Response{data=chaoxingDomain.CourseWorkDetail}
// @Failure 401 {object} response.Response "未登录"
// @Failure 400 {object} response.Response "参数错误或未绑定"
// @Router /chaoxing/course-works [get]
func (h *Handler) GetCourseWorks(c *gin.Context) {
	userID, ok := middleware.MustGetUserID(c)
	if !ok {
		return
	}

	result, err := h.svc.GetCourseWorks(c.Request.Context(), userID,
		c.Query("courseId"), c.Query("classId"), c.Query("cpi"))
	if err != nil {
		response.FailUpstream(c, err, "获取课程作业失败")
		return
	}
	// 显式引用 chaoxingDomain.CourseWorkDetail 以便 swag 解析注释中的类型引用
	var _ *chaoxingDomain.CourseWorkDetail = result
	response.Success(c, result)
}
