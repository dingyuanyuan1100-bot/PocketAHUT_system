package domain

// NewsItem 新闻条目
type NewsItem struct {
	Title   string `json:"title"`   // 新闻标题
	Content string `json:"content"` // 内容
	Date    string `json:"date"`    // 发布日期
	URL     string `json:"url"`     // 原文链接
}

// ArticleContent 文章详情
type ArticleContent struct {
	Title   string `json:"title"`   // 文章标题
	Content string `json:"content"` // HTML正文内容
}
