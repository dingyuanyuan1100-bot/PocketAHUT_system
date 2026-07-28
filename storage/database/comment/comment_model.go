package comment

import "time"

// Comment 窗口评论
type Comment struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	WindowID  int       `json:"window_id" gorm:"index:idx_comments_window_id;not null;comment:窗口ID;index:idx_comments_list,priority:1;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	UserID    int       `json:"user_id" gorm:"index:idx_comments_user_id;not null;comment:用户ID"`
	Content   string    `json:"content" gorm:"type:text;not null;comment:评论内容"`
	Status    int       `json:"status" gorm:"not null;default:0;comment:状态 0-待审核 1-已通过 -1-已拒绝;index:idx_comments_list,priority:2"`
	CreatedAt time.Time `json:"created_at" gorm:"not null;autoCreateTime;comment:创建时间;index:idx_comments_created_at;index:idx_comments_list,priority:3,sort:desc"`
}

const (
	CommentStatusPending  = 0  // 待审核
	CommentStatusApproved = 1  // 已通过
	CommentStatusRejected = -1 // 已拒绝
)
