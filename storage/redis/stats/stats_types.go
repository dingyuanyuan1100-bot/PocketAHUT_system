package stats

// PathCount 路径访问次数
type PathCount struct {
	Path  string `json:"path"`
	Count int64  `json:"count"`
}
