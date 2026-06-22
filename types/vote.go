package types

// ---------- 请求 ----------

// VoteSubmitRequest 打分提交请求
type VoteSubmitRequest struct {
	Tasks []VoteTaskItem `json:"tasks" binding:"required"`
}

// VoteTaskItem 单条打分
type VoteTaskItem struct {
	TaskID     int `json:"task_id" binding:"required"`
	ScoreLeft  int `json:"score_left" binding:"required"`
	ScoreRight int `json:"score_right" binding:"required"`
}

// VoteRankingQuery 排行榜查询参数
type VoteRankingQuery struct {
	Page        int `form:"page"`
	Size        int `form:"size"`
	CampusID    int `form:"campus_id"`
	CafeteriaID int `form:"cafeteria_id"`
}

// ---------- 响应 ----------

// VoteTaskVO 任务视图
type VoteTaskVO struct {
	ID            int    `json:"id"`
	LeftWindowID  int    `json:"left_window_id"`
	RightWindowID int    `json:"right_window_id"`
	LeftName      string `json:"left_name"`
	RightName     string `json:"right_name"`
	ScoreLeft     int    `json:"score_left"`  // -1 未打分
	ScoreRight    int    `json:"score_right"` // -1 未打分
	Status        int    `json:"status"`      // 0-待提交 1-已提交
}

// RankingVO 排行视图
type RankingVO struct {
	Rank          int     `json:"rank"`
	WindowID      int     `json:"window_id"`
	WindowName    string  `json:"window_name"`
	CafeteriaName string  `json:"cafeteria_name"`
	AvgScore      float64 `json:"avg_score"`
	BayesianScore float64 `json:"bayesian_score"`
	TotalVotes    int     `json:"total_votes"`
}
