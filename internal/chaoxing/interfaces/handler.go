package interfaces

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/domye/campus/internal/chaoxing/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
)

// ServiceInterface 学习通业务接口，便于测试 mock
type ServiceInterface interface {
	GetCourses(ctx context.Context, userID string) (*application.CoursesResponse, error)
	GetWorks(ctx context.Context, userID string) (*application.WorksResponse, error)
	GetUnfinishedWorks(ctx context.Context, userID string) (*application.WorksResponse, error)
	GetCourseWorks(ctx context.Context, userID, courseID, clazzID, cpi string) (*application.CourseWorkDetail, error)
}

// Handler 学习通 HTTP 处理器
type Handler struct {
	svc ServiceInterface
}

// NewHandler 创建学习通处理器
func NewHandler(svc ServiceInterface) *Handler {
	return &Handler{svc: svc}
}

// GetCourses godoc
// @Summary 查询课程列表
// @Description 获取已绑定学习通账号的所有课程列表
// @Tags 学习通
// @Security BearerAuth
// @Success 200 {object} response.Response{data=application.CoursesResponse}
// @Failure 401 {object} response.Response "未登录"
// @Failure 400 {object} response.Response "未绑定或获取失败"
// @Router /api/chaoxing/courses [get]
func (h *Handler) GetCourses(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return
	}

	result, err := h.svc.GetCourses(c.Request.Context(), userID)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUpstreamError, "获取课程列表失败: "+err.Error()))
		return
	}
	response.Success(c, result)
}

// GetWorks godoc
// @Summary 查询全部作业
// @Description 获取已绑定学习通账号的全部课程作业（含已提交和未提交）
// @Tags 学习通
// @Security BearerAuth
// @Success 200 {object} response.Response{data=application.WorksResponse}
// @Failure 401 {object} response.Response "未登录"
// @Failure 400 {object} response.Response "未绑定或获取失败"
// @Router /api/chaoxing/works [get]
func (h *Handler) GetWorks(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return
	}

	result, err := h.svc.GetWorks(c.Request.Context(), userID)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUpstreamError, "获取作业列表失败: "+err.Error()))
		return
	}
	response.Success(c, result)
}

// GetUnfinished godoc
// @Summary 查询未完成作业
// @Description 获取已绑定学习通账号的未完成作业列表（过滤已提交和已批阅）
// @Tags 学习通
// @Security BearerAuth
// @Success 200 {object} response.Response{data=application.WorksResponse}
// @Failure 401 {object} response.Response "未登录"
// @Failure 400 {object} response.Response "未绑定或获取失败"
// @Router /api/chaoxing/unfinished [get]
func (h *Handler) GetUnfinished(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return
	}

	result, err := h.svc.GetUnfinishedWorks(c.Request.Context(), userID)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUpstreamError, "获取未完成作业失败: "+err.Error()))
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
// @Success 200 {object} response.Response{data=application.CourseWorkDetail}
// @Failure 401 {object} response.Response "未登录"
// @Failure 400 {object} response.Response "参数错误或未绑定"
// @Router /api/chaoxing/course-works [get]
func (h *Handler) GetCourseWorks(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return
	}

	result, err := h.svc.GetCourseWorks(c.Request.Context(), userID,
		c.Query("courseId"), c.Query("classId"), c.Query("cpi"))
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUpstreamError, "获取课程作业失败: "+err.Error()))
		return
	}
	response.Success(c, result)
}
