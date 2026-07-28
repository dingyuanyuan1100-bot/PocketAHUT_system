package interfaces

import (
	"context"

	"github.com/domye/campus/internal/news/application"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
)

// ServiceInterface 新闻业务接口，便于测试 mock
type ServiceInterface interface {
	GetNews(ctx context.Context, newsType application.NewsType) ([]application.NewsItem, error)
	GetAllNews(ctx context.Context) ([]application.NewsItem, error)
	GetArticleContent(ctx context.Context, articleURL string, userID string) (*application.ArticleContent, error)
}

// Handler 新闻 HTTP 处理器
type Handler struct {
	svc ServiceInterface
}

// NewHandler 创建新闻处理器
func NewHandler(s ServiceInterface) *Handler {
	return &Handler{svc: s}
}

// GetArticle 获取文章正文
// @Summary 获取文章正文
// @Description 根据文章URL获取完整HTML正文内容（jwc 文章需已绑定 VPN 账号）
// @Tags 新闻
// @Security BearerAuth
// @Param url query string true "文章URL"
// @Success 200 {object} response.Response{data=application.ArticleContent}
// @Failure 400 {object} response.Response "参数错误或获取失败"
// @Router /news/article [get]
func (h *Handler) GetArticle(c *gin.Context) {
	articleURL := c.Query("url")
	if articleURL == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "缺少url参数"))
		return
	}

	// 从 JWT 上下文获取当前用户（用于 VPN 会话隔离）
	userID := middleware.GetUserID(c)

	content, err := h.svc.GetArticleContent(c.Request.Context(), articleURL, userID)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeUpstreamError, err.Error(), err))
		return
	}

	response.Success(c, content)
}

// GetNews 获取新闻列表
// @Summary 获取新闻列表
// @Description 获取学校新闻（学业通知/公告通知/学校要闻），不传type则获取全部并按时间排序
// @Tags 新闻
// @Param type query string false "新闻类别: academic(学业通知) / announcement(公告通知) / school(学校要闻)，不传则返回全部"
// @Success 200 {object} response.Response{data=[]application.NewsItem}
// @Failure 400 {object} response.Response "获取失败"
// @Router /news [get]
func (h *Handler) GetNews(c *gin.Context) {
	newsType := c.Query("type")

	var news []application.NewsItem
	var err error

	if newsType == "" {
		news, err = h.svc.GetAllNews(c.Request.Context())
	} else {
		news, err = h.svc.GetNews(c.Request.Context(), application.NewsType(newsType))
	}

	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeUpstreamError, err.Error(), err))
		return
	}

	response.Success(c, news)
}
