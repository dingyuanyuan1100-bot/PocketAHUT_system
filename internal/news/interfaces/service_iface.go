package interfaces

import (
	"context"

	"github.com/domye/campus/internal/news/application"
	"github.com/domye/campus/internal/news/domain"
)

// service 新闻业务服务的消费方接口。
type service interface {
	GetAllNews(ctx context.Context) ([]domain.NewsItem, error)
	GetNews(ctx context.Context, newsType application.NewsType) ([]domain.NewsItem, error)
	GetArticleContent(ctx context.Context, articleURL string, userID string) (*domain.ArticleContent, error)
}
