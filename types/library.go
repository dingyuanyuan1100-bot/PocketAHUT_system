package types

// LibrarySearchResult 单本书检索结果项
type LibrarySearchResult struct {
	ID          string `json:"id"`          // 图书ID
	Title       string `json:"title"`       // 题名
	CallNo      string `json:"callNo"`      // 索书号
	Author      string `json:"author"`      // 责任者
	Publisher   string `json:"publisher"`   // 出版社
	PubYear     string `json:"pubYear"`     // 出版年
	TotalCount  int    `json:"totalCount"`  // 总馆藏
	AvailCount  int    `json:"availCount"`  // 可借数量
}

// LibrarySearchResponse 检索响应
type LibrarySearchResponse struct {
	Total    int                   `json:"total"`
	Page     int                   `json:"page"`
	PageSize int                   `json:"pageSize"`
	Results  []LibrarySearchResult `json:"results"`
}

// LibraryHolding 馆藏信息条目
type LibraryHolding struct {
	CallNo     string `json:"callNo"`
	Location   string `json:"location"`
	Total      int    `json:"total"`
	Available  int    `json:"available"`
}

// LibraryBookDetail 图书详情
type LibraryBookDetail struct {
	ID        string           `json:"id"`
	Title     string           `json:"title"`
	Authors   []string         `json:"authors"`   // 可点击的链接
	Publisher string           `json:"publisher"`
	PubYear   string           `json:"pubYear"`
	ISBN      string           `json:"isbn"`
	Holdings  []LibraryHolding `json:"holdings"`
}
