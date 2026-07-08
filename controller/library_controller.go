package controller

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/service"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

type LibraryHandler struct {
	svc *service.LibraryService
}

func NewLibraryHandler(svc *service.LibraryService) *LibraryHandler {
	return &LibraryHandler{svc: svc}
}

// SearchBooks godoc
// @Summary 检索图书
// @Description 通过图书馆微信公众号接口检索图书（移动版汇文系统）
// @Tags 图书馆
// @Param keyword query string true "检索词"
// @Param page query int false "页码，默认1"
// @Success 200 {object} common.Response{data=types.LibrarySearchResponse}
// @Failure 400 {object} common.Response "参数错误"
// @Failure 500 {object} common.Response "上游服务错误"
// @Router /library/search [get]
func (h *LibraryHandler) SearchBooks(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		common.FailWithError(c, types.NewAppError(types.ErrCodeMissingParam, "检索词不能为空"))
		return
	}

	page := getPage(c)

	result, err := h.svc.SearchBooks(keyword, page)
	if err != nil {
		common.FailWithError(c, types.WrapAppError(types.ErrCodeUpstreamError, "图书馆检索失败", err))
		return
	}

	common.Success(c, result)
}

// GetBookDetail godoc
// @Summary 获取图书详情
// @Description 获取图书的详细信息和馆藏信息
// @Tags 图书馆
// @Param id query string true "图书ID"
// @Success 200 {object} common.Response{data=types.LibraryBookDetail}
// @Failure 400 {object} common.Response "参数错误"
// @Failure 500 {object} common.Response "上游服务错误"
// @Router /library/detail [get]
func (h *LibraryHandler) GetBookDetail(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		common.FailWithError(c, types.NewAppError(types.ErrCodeMissingParam, "图书ID不能为空"))
		return
	}

	detail, err := h.svc.GetBookDetail(id)
	if err != nil {
		common.FailWithError(c, types.WrapAppError(types.ErrCodeUpstreamError, "获取图书详情失败", err))
		return
	}

	common.Success(c, detail)
}
