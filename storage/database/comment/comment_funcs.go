package comment

import "context"

// ---------- 包级便捷函数（委托到 Default） ----------

func Create(ctx context.Context, c *Comment) error {
	return Default.Create(ctx, c)
}

func ListByWindow(ctx context.Context, windowID, page, size int) (total int64, comments []Comment, err error) {
	return Default.ListByWindow(ctx, windowID, page, size)
}

func Delete(ctx context.Context, commentID, userID int) (int64, error) {
	return Default.Delete(ctx, commentID, userID)
}

func DeleteByID(ctx context.Context, commentID int) (int64, error) {
	return Default.DeleteByID(ctx, commentID)
}

func Approve(ctx context.Context, commentID, status int) (int64, error) {
	return Default.Approve(ctx, commentID, status)
}

func AdminCount(ctx context.Context, statusFilter string) (int64, error) {
	return Default.AdminCount(ctx, statusFilter)
}

func AdminList(ctx context.Context, statusFilter string, page, size int) ([]AdminCommentRow, error) {
	return Default.AdminList(ctx, statusFilter, page, size)
}

func Random(ctx context.Context, limit int) ([]RandomCommentRow, error) {
	return Default.Random(ctx, limit)
}

func GetByID(ctx context.Context, id int) (*Comment, error) {
	return Default.GetByID(ctx, id)
}
