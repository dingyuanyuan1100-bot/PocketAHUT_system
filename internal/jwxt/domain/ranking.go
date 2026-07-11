package domain

// JwxtRankingProofResponse 成绩排名证明解析结果
type JwxtRankingProofResponse struct {
	MajorRank  string `json:"major_rank"`  // 专业排名
	MajorTotal string `json:"major_total"` // 专业总人数
	AvgScore   string `json:"avg_score"`   // 平均学分绩
}
