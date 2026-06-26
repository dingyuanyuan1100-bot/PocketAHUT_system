package controller

import (
	"github.com/domye/campus/common"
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
// @Description 根据文章URL获取完整HTML正文内容
// @Tags 新闻
// @Param url query string true "文章URL"
// @Success 200 {object} common.Response{data=types.ArticleContent}
// @Failure 400 {object} common.Response "参数错误或获取失败"
// @Router /news/article [get]
func (h *NewsHandler) GetArticle(c *gin.Context) {
	articleURL := c.Query("url")
	if articleURL == "" {
		common.Fail(c, 400, "缺少url参数")
		return
	}

	content, err := h.svc.GetArticleContent(articleURL)
	if err != nil {
		common.Fail(c, 400, err.Error())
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
		news, err = h.svc.GetAllNews()
	} else {
		news, err = h.svc.GetNews(service.NewsType(newsType))
	}

	if err != nil {
		common.Fail(c, 400, err.Error())
		return
	}

	common.Success(c, news)
}
