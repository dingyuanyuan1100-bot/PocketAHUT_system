package interfaces

import (
	"github.com/domye/campus/internal/library/application"
	libraryDomain "github.com/domye/campus/internal/library/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// Handler 图书馆 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建图书馆处理器
func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

// SearchBooks godoc
// @Summary 检索图书
// @Description 根据关键词检索图书馆藏书
// @Tags 图书馆
// @Param keyword query string true "检索关键词"
// @Param page query int false "页码"
// @Success 200 {object} response.Response{data=libraryDomain.SearchResponse}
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
		response.FailUpstream(c, err, "图书馆检索失败")
		return
	}
	// 显式引用 libraryDomain.SearchResponse 以便 swag 解析注释中的类型引用
	var _ *libraryDomain.SearchResponse = result
	response.Success(c, result)
}

// GetBookDetail godoc
// @Summary 获取图书详情
// @Description 获取图书馆藏书的详细信息和馆藏状况
// @Tags 图书馆
// @Param id query string true "图书ID"
// @Success 200 {object} response.Response{data=libraryDomain.BookDetail}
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
		response.FailUpstream(c, err, "获取图书详情失败")
		return
	}
	// 显式引用 libraryDomain.BookDetail 以便 swag 解析注释中的类型引用
	var _ *libraryDomain.BookDetail = detail
	response.Success(c, detail)
}
