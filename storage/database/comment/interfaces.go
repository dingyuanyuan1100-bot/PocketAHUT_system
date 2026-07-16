package comment

import "context"

// RepoInterface 评论仓库接口
type RepoInterface interface {
	Create(ctx context.Context, c *Comment) error
	ListByWindow(ctx context.Context, windowID, page, size int) (total int64, comments []Comment, err error)
	Delete(ctx context.Context, commentID, userID int) (int64, error)
	DeleteByID(ctx context.Context, commentID int) (int64, error)
	Approve(ctx context.Context, commentID, status int) (int64, error)
	AdminCount(ctx context.Context, statusFilter string) (int64, error)
	AdminList(ctx context.Context, statusFilter string, page, size int) ([]AdminCommentRow, error)
	Random(ctx context.Context, limit int) ([]RandomCommentRow, error)
	GetByID(ctx context.Context, id int) (*Comment, error)
}
