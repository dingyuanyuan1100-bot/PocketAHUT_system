package domain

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
