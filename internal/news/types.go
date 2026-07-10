package news

// NewsItem 新闻条目
type NewsItem struct {
	Title   string `json:"title"`   // 新闻标题
	Content string `json:"content"` // 内容
	Date    string `json:"date"`    // 发布日期
	Url     string `json:"url"`     // 原文链接
}

// ArticleContent 文章详情
type ArticleContent struct {
	Title   string `json:"title"`   // 文章标题
	Content string `json:"content"` // HTML正文内容
}

// NewsType 新闻类别
type NewsType string

const (
	NewsAcademic     NewsType = "academic"     // 学业通知
	NewsAnnouncement NewsType = "announcement" // 公告通知
	NewsSchool       NewsType = "school"       // 学校要闻
)
