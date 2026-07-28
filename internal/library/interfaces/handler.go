package interfaces

import (
	"github.com/domye/campus/internal/library/application"
	"github.com/domye/campus/pkg/httputil"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
)

// ServiceInterface 图书馆业务接口，便于测试 mock
type ServiceInterface interface {
	SearchBooks(keyword string, page int) (*application.SearchResponse, error)
	GetBookDetail(id string) (*application.BookDetail, error)
}

// Handler 图书馆 HTTP 处理器
type Handler struct {
	svc ServiceInterface
}

// NewHandler 创建图书馆处理器
func NewHandler(s ServiceInterface) *Handler {
	return &Handler{svc: s}
}

// SearchBooks godoc
// @Summary 检索图书
// @Description 根据关键词检索图书馆藏书
// @Tags 图书馆
// @Param keyword query string true "检索关键词"
// @Param page query int false "页码"
// @Success 200 {object} response.Response{data=application.SearchResponse}
// @Failure 400 {object} response.Response "参数错误或检索失败"
// @Router /library/search [get]
func (h *Handler) SearchBooks(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "检索词不能为空"))
		return
	}

	result, err := h.svc.SearchBooks(keyword, httputil.GetPage(c))
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "图书馆检索失败", err))
		return
	}
	response.Success(c, result)
}

// GetBookDetail godoc
// @Summary 获取图书详情
// @Description 获取图书馆藏书的详细信息和馆藏状况
// @Tags 图书馆
// @Param id query string true "图书ID"
// @Success 200 {object} response.Response{data=application.BookDetail}
// @Failure 400 {object} response.Response "参数错误或获取失败"
// @Router /library/detail [get]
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
