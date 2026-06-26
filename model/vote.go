package model

import "time"

// VoteTask 每日配对待办
type VoteTask struct {
	ID            int       `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID        string    `json:"user_id" gorm:"index:idx_vt_user_date;size:32;not null"`
	Date          string    `json:"date" gorm:"index:idx_vt_user_date;size:10;not null"`
	LeftWindowID  int       `json:"left_window_id" gorm:"not null"`
	RightWindowID int       `json:"right_window_id" gorm:"not null"`
	ScoreLeft     int       `json:"score_left" gorm:"default:-1"`
	ScoreRight    int       `json:"score_right" gorm:"default:-1"`
	Status        int       `json:"status" gorm:"default:0"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime"`
}

// VoteRecord 打分详情（永久留存）
type VoteRecord struct {
	ID            int       `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID        string    `json:"user_id" gorm:"index;size:32;not null"`
	TaskID        int       `json:"task_id" gorm:"uniqueIndex;not null"`
	LeftWindowID  int       `json:"left_window_id" gorm:"index;not null"`
	RightWindowID int       `json:"right_window_id" gorm:"index;not null"`
	ScoreLeft     int       `json:"score_left" gorm:"not null"`
	ScoreRight    int       `json:"score_right" gorm:"not null"`
	IsValid       int       `json:"is_valid" gorm:"not null;default:1"`
	InvalidReason *string   `json:"invalid_reason" gorm:"size:64"`
	CreatedAt     time.Time `json:"created_at" gorm:"not null;autoCreateTime"`
}

// WindowRanking 窗口评分统计（定时刷新）
type WindowRanking struct {
	ID            int       `json:"id" gorm:"primaryKey;autoIncrement"`
	WindowID      int       `json:"window_id" gorm:"uniqueIndex;not null"`
	AvgScore      float64   `json:"avg_score" gorm:"type:decimal(5,2);not null;default:0"`
	BayesianScore float64   `json:"bayesian_score" gorm:"type:decimal(5,2);not null;default:0"`
	TotalVotes    int       `json:"total_votes" gorm:"not null;default:0"`
	TotalScore    float64   `json:"total_score" gorm:"type:decimal(12,2);not null;default:0"`
	CalculatedAt  time.Time `json:"calculated_at" gorm:"not null;autoCreateTime"`
}
