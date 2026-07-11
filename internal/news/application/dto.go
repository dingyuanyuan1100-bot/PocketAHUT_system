package application

import "github.com/domye/campus/internal/news/domain"

// ---------- 领域类型别名 ----------

type (
	NewsItem       = domain.NewsItem
	ArticleContent = domain.ArticleContent
)

// ---------- 枚举类型 ----------

// NewsType 新闻类别
type NewsType string

const (
	NewsAcademic     NewsType = "academic"     // 学业通知
	NewsAnnouncement NewsType = "announcement" // 公告通知
	NewsSchool       NewsType = "school"       // 学校要闻
)
