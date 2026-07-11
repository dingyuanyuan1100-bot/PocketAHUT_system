package interfaces

import (
	"github.com/domye/campus/internal/library/application"
	"github.com/domye/campus/internal/shared"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
)

// Handler 图书馆 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建图书馆处理器
func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

// SearchBooks 检索图书
func (h *Handler) SearchBooks(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "检索词不能为空"))
		return
	}

	result, err := h.svc.SearchBooks(keyword, shared.GetPage(c))
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "图书馆检索失败", err))
		return
	}
	response.Success(c, result)
}

// GetBookDetail 获取图书详情
func (h *Handler) GetBookDetail(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "图书ID不能为空"))
		return
	}

	detail, err := h.svc.GetBookDetail(id)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "获取图书详情失败", err))
		return
	}
	response.Success(c, detail)
}
