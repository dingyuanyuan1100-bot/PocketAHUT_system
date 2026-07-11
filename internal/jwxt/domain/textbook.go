package domain

// JwxtTextbookItem 教材信息条目
type JwxtTextbookItem struct {
	CourseName   string `json:"course_name"`   // 课程名称
	ISBN         string `json:"isbn"`          // ISBN书号
	TextbookName string `json:"textbook_name"` // 教材名称
	Edition      string `json:"edition"`       // 版次
	Publisher    string `json:"publisher"`     // 出版社
	Remark       string `json:"remark"`        // 备注
	Teacher      string `json:"teacher"`       // 上课教师
	OrderStatus  string `json:"order_status"`  // 征订状态
}
