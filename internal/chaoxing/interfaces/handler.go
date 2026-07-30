package interfaces

import (
	"github.com/gin-gonic/gin"

	"github.com/domye/campus/internal/chaoxing/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
)

// Handler 学习通 HTTP 处理器。
type Handler struct {
	svc *application.Service
}

// NewHandler 创建学习通处理器。
func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

func getUserID(c *gin.Context) (string, bool) {
	uid := middleware.GetUserID(c)
	if uid == "" {
		return "", false
	}
	return uid, true
}

// GetCourses 获取学习通课程列表（需先绑定）。
func (h *Handler) GetCourses(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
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

// GetWorks 获取全部作业（含已提交）。
func (h *Handler) GetWorks(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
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

// GetUnfinished 获取未完成作业。
func (h *Handler) GetUnfinished(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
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
