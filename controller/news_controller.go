package controller

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/service"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

type NewsHandler struct {
	svc *service.NewsService
}

func NewNewsHandler(svc *service.NewsService) *NewsHandler {
	return &NewsHandler{svc: svc}
}

// GetArticle godoc
// @Summary 获取文章正文
// @Description 根据文章URL获取完整HTML正文内容（jwc 文章需已绑定 VPN 账号）
// @Tags 新闻
// @Security BearerAuth
// @Param url query string true "文章URL"
// @Success 200 {object} common.Response{data=types.ArticleContent}
// @Failure 400 {object} common.Response "参数错误或获取失败"
// @Router /news/article [get]
func (h *NewsHandler) GetArticle(c *gin.Context) {
	articleURL := c.Query("url")
	if articleURL == "" {
		common.FailWithError(c, types.NewAppError(types.ErrCodeMissingParam, "缺少url参数"))
		return
	}

	// 从 JWT 上下文获取当前用户（用于 VPN 会话隔离）
	userID := middleware.GetUserID(c)

	content, err := h.svc.GetArticleContent(c.Request.Context(), articleURL, userID)
	if err != nil {
		common.FailWithError(c, types.WrapAppError(types.ErrCodeUpstreamError, err.Error(), err))
		return
	}

	common.Success(c, content)
}

// GetNews godoc
// @Summary 获取新闻列表
// @Description 获取学校新闻（学业通知/公告通知/学校要闻），不传type则获取全部并按时间排序
// @Tags 新闻
// @Param type query string false "新闻类别: academic(学业通知) / announcement(公告通知) / school(学校要闻)，不传则返回全部"
// @Success 200 {object} common.Response{data=[]types.NewsItem}
// @Failure 400 {object} common.Response "获取失败"
// @Router /news [get]
func (h *NewsHandler) GetNews(c *gin.Context) {
	newsType := c.Query("type")

	var news []types.NewsItem
	var err error

	if newsType == "" {
		news, err = h.svc.GetAllNews(c.Request.Context())
	} else {
		news, err = h.svc.GetNews(c.Request.Context(), service.NewsType(newsType))
	}

	if err != nil {
		common.FailWithError(c, types.WrapAppError(types.ErrCodeUpstreamError, err.Error(), err))
		return
	}

	common.Success(c, news)
}
