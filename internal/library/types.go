package library

// SearchResult 单本书检索结果项
type SearchResult struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	CallNo     string `json:"callNo"`
	Author     string `json:"author"`
	Publisher  string `json:"publisher"`
	PubYear    string `json:"pubYear"`
	TotalCount int    `json:"totalCount"`
	AvailCount int    `json:"availCount"`
}

// SearchResponse 检索响应
type SearchResponse struct {
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"pageSize"`
	Results  []SearchResult  `json:"results"`
}

// Holding 馆藏信息条目
type Holding struct {
	CallNo    string `json:"callNo"`
	Location  string `json:"location"`
	Total     int    `json:"total"`
	Available int    `json:"available"`
}

// BookDetail 图书详情
type BookDetail struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Authors   []string  `json:"authors"`
	Publisher string    `json:"publisher"`
	PubYear   string    `json:"pubYear"`
	ISBN      string    `json:"isbn"`
	Holdings  []Holding `json:"holdings"`
}
