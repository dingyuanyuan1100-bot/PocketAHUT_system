package application

import (
	"context"
	"errors"
	"time"

	canteenDB "github.com/domye/campus/storage/database/canteen"
	commentDB "github.com/domye/campus/storage/database/comment"
	userDB "github.com/domye/campus/storage/database/user"
	"gorm.io/gorm"
)

// ---------- Comment DTO ----------

// CommentVO 评论视图
type CommentVO struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Username  string    `json:"username"`
	Content   string    `json:"content"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	IsOwner   bool      `json:"is_owner"`
}

// CommentRandomVO 随机评论
type CommentRandomVO struct {
	ID          int       `json:"id"`
	Content     string    `json:"content"`
	Username    string    `json:"username"`
	WindowID    int       `json:"window_id"`
	WindowName  string    `json:"window_name"`
	CanteenName string    `json:"canteen_name"`
	CampusName  string    `json:"campus_name"`
	CreatedAt   time.Time `json:"created_at"`
}

// CommentAdminListRow 管理后台评论行
type CommentAdminListRow struct {
	ID          int    `json:"id"`
	UserID      int    `json:"user_id"`
	Username    string `json:"username"`
	Content     string `json:"content"`
	Status      int    `json:"status"`
	CreatedAt   string `json:"created_at"`
	WindowID    int    `json:"window_id"`
	WindowName  string `json:"window_name"`
	CanteenName string `json:"canteen_name"`
	CampusName  string `json:"campus_name"`
}

var (
	ErrCommentNotFound  = errors.New("资源不存在")
	ErrContentEmpty     = errors.New("评论内容不能为空")
)

// ---------- CommentService ----------

// CommentService 评论服务
type CommentService struct {
	dbRepo       commentDB.RepoInterface
	userRepo     userDB.UserRepoInterface
	windowRepo   canteenDB.RepoInterface
}

// NewCommentService 创建评论服务
func NewCommentService(dbRepo commentDB.RepoInterface, userRepo userDB.UserRepoInterface, windowRepo canteenDB.RepoInterface) *CommentService {
	return &CommentService{dbRepo: dbRepo, userRepo: userRepo, windowRepo: windowRepo}
}

// Create 发表评论
func (cs *CommentService) Create(ctx context.Context, windowID, userID int, content string) (*commentDB.Comment, error) {
	if content == "" {
		return nil, ErrContentEmpty
	}
	if _, err := cs.windowRepo.GetWindowByID(ctx, windowID); err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("窗口不存在")
		}
		return nil, err
	}
	comment := &commentDB.Comment{
		WindowID: windowID,
		UserID:   userID,
		Content:  content,
		Status:   commentDB.CommentStatusPending,
	}
	if err := cs.dbRepo.Create(ctx, comment); err != nil {
		return nil, err
	}
	return comment, nil
}

// ListByWindow 获取窗口评论列表
func (cs *CommentService) ListByWindow(ctx context.Context, windowID, page, size, currentUserID int) (total int64, list []CommentVO, err error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	total, comments, err := cs.dbRepo.ListByWindow(ctx, windowID, page, size)
	if err != nil {
		return 0, nil, err
	}

	list = make([]CommentVO, len(comments))
	userIDs := make([]int, len(comments))
	for i, c := range comments {
		userIDs[i] = c.UserID
	}
	userMap, _ := cs.userRepo.GetUsersByIDs(ctx, userIDs)
	for i, c := range comments {
		username := "匿名用户"
		if u, ok := userMap[c.UserID]; ok {
			username = u.Username
		}
		list[i] = CommentVO{
			ID: c.ID, UserID: c.UserID, Username: username,
			Content: c.Content, Status: c.Status,
			CreatedAt: c.CreatedAt, IsOwner: c.UserID == currentUserID,
		}
	}
	return total, list, nil
}

// Delete 删除自己的评论
func (cs *CommentService) Delete(ctx context.Context, commentID, userID int) error {
	affected, err := cs.dbRepo.Delete(ctx, commentID, userID)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrCommentNotFound
	}
	return nil
}

// AdminDelete 管理员删除评论
func (cs *CommentService) AdminDelete(ctx context.Context, commentID int) error {
	affected, err := cs.dbRepo.DeleteByID(ctx, commentID)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrCommentNotFound
	}
	return nil
}

// AdminApprove 管理员审核评论
func (cs *CommentService) AdminApprove(ctx context.Context, commentID int, status int) error {
	affected, err := cs.dbRepo.Approve(ctx, commentID, status)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrCommentNotFound
	}
	return nil
}

// AdminList 管理员评论列表
func (cs *CommentService) AdminList(ctx context.Context, page, size int, statusFilter string) (total int64, rows []CommentAdminListRow, err error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}

	total, err = cs.dbRepo.AdminCount(ctx, statusFilter)
	if err != nil {
		return 0, nil, err
	}

	tmp, err := cs.dbRepo.AdminList(ctx, statusFilter, page, size)
	if err != nil {
		return 0, nil, err
	}

	userIDs := make([]int, len(tmp))
	for i, r := range tmp {
		userIDs[i] = r.UserID
	}
	userMap, _ := cs.userRepo.GetUsersByIDs(ctx, userIDs)

	rows = make([]CommentAdminListRow, len(tmp))
	for i, r := range tmp {
		username := "匿名用户"
		if u, ok := userMap[r.UserID]; ok {
			username = u.Username
		}
		rows[i] = CommentAdminListRow{
			ID: r.ID, UserID: r.UserID, Username: username,
			Content: r.Content, Status: r.Status,
			CreatedAt: r.CreatedAt.Format("2006-01-02 15:04:05"),
			WindowID:  r.WindowID, WindowName: r.WindowName,
			CanteenName: canteenDB.CanteenNames[r.CanteenID],
			CampusName:  canteenDB.CampusNames[r.CampusID],
		}
	}
	return total, rows, nil
}

// Random 随机获取已通过评论
func (cs *CommentService) Random(ctx context.Context, limit int) ([]CommentRandomVO, error) {
	if limit < 1 {
		limit = 5
	}

	rows, err := cs.dbRepo.Random(ctx, limit)
	if err != nil {
		return nil, err
	}

	userIDs := make([]int, len(rows))
	for i, r := range rows {
		userIDs[i] = r.UserID
	}
	userMap, _ := cs.userRepo.GetUsersByIDs(ctx, userIDs)

	result := make([]CommentRandomVO, len(rows))
	for i, r := range rows {
		username := "匿名用户"
		if u, ok := userMap[r.UserID]; ok {
			username = u.Username
		}
		result[i] = CommentRandomVO{
			ID: r.ID, Content: r.Content, Username: username,
			WindowID: r.WindowID, WindowName: r.WindowName,
			CanteenName: canteenDB.CanteenNames[r.CanteenID],
			CampusName:  canteenDB.CampusNames[r.CampusID],
			CreatedAt:   r.CreatedAt,
		}
	}
	return result, nil
}
