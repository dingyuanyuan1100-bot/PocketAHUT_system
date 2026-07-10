package service

import (
	"context"
	"strconv"
	"time"

	canteenDB "github.com/domye/campus/storage/database/canteen"
	commentDB "github.com/domye/campus/storage/database/comment"
	userDB "github.com/domye/campus/storage/database/user"
)

type CommentVO struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Username  string    `json:"username"`
	Content   string    `json:"content"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	IsOwner   bool      `json:"is_owner"`
}

type RandomCommentVO struct {
	ID          int       `json:"id"`
	Content     string    `json:"content"`
	Username    string    `json:"username"`
	WindowID    int       `json:"window_id"`
	WindowName  string    `json:"window_name"`
	CanteenName string    `json:"canteen_name"`
	CampusName  string    `json:"campus_name"`
	CreatedAt   time.Time `json:"created_at"`
}

type CommentService struct {
	repo *commentDB.Repo
}

func NewCommentService(repo *commentDB.Repo) *CommentService {
	return &CommentService{repo: repo}
}

func (s *CommentService) Create(ctx context.Context, windowID, userID int, content string) (*commentDB.Comment, error) {
	if content == "" {
		return nil, strconv.ErrSyntax // internal sentinel; caller must wrap
	}
	comment := &commentDB.Comment{
		WindowID: windowID,
		UserID:   userID,
		Content:  content,
		Status:   commentDB.CommentStatusPending,
	}
	if err := s.repo.Create(ctx, comment); err != nil {
		return nil, err
	}
	return comment, nil
}

func (s *CommentService) ListByWindow(ctx context.Context, windowID, page, size, currentUserID int) (total int64, list []CommentVO, err error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	total, comments, err := s.repo.ListByWindow(ctx, windowID, page, size)
	if err != nil {
		return 0, nil, err
	}

	list = make([]CommentVO, len(comments))
	userIDs := make([]int, len(comments))
	for i, c := range comments {
		userIDs[i] = c.UserID
	}
	userMap, _ := userDB.GetUsersByIDs(ctx, userIDs)
	for i, c := range comments {
		username := "匿名用户"
		if u, ok := userMap[c.UserID]; ok {
			username = u.Username
		}
		list[i] = CommentVO{
			ID:        c.ID,
			UserID:    c.UserID,
			Username:  username,
			Content:   c.Content,
			Status:    c.Status,
			CreatedAt: c.CreatedAt,
			IsOwner:   c.UserID == currentUserID,
		}
	}
	return total, list, nil
}

func (s *CommentService) Delete(ctx context.Context, commentID, userID int) error {
	affected, err := s.repo.Delete(ctx, commentID, userID)
	if err != nil {
		return err
	}
	if affected == 0 {
		return strconv.ErrSyntax // "评论不存在或无权删除"
	}
	return nil
}

func (s *CommentService) AdminDelete(ctx context.Context, commentID int) error {
	affected, err := s.repo.DeleteByID(ctx, commentID)
	if err != nil {
		return err
	}
	if affected == 0 {
		return strconv.ErrSyntax // "评论不存在"
	}
	return nil
}

func (s *CommentService) AdminApprove(ctx context.Context, commentID int, status int) error {
	affected, err := s.repo.Approve(ctx, commentID, status)
	if err != nil {
		return err
	}
	if affected == 0 {
		return strconv.ErrSyntax // "评论不存在或已审核"
	}
	return nil
}

// AdminListRow 管理后台评论列表行
type AdminListRow struct {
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

// AdminList 管理后台评论列表（分页 + 状态筛选）
func (s *CommentService) AdminList(ctx context.Context, page, size int, statusFilter string) (total int64, rows []AdminListRow, err error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}

	total, err = s.repo.AdminCount(ctx, statusFilter)
	if err != nil {
		return 0, nil, err
	}

	tmp, err := s.repo.AdminList(ctx, statusFilter, page, size)
	if err != nil {
		return 0, nil, err
	}

	userIDs := make([]int, len(tmp))
	for i, r := range tmp {
		userIDs[i] = r.UserID
	}
	userMap, _ := userDB.GetUsersByIDs(ctx, userIDs)

	rows = make([]AdminListRow, len(tmp))
	for i, r := range tmp {
		username := "匿名用户"
		if u, ok := userMap[r.UserID]; ok {
			username = u.Username
		}
		rows[i] = AdminListRow{
			ID:          r.ID,
			UserID:      r.UserID,
			Username:    username,
			Content:     r.Content,
			Status:      r.Status,
			CreatedAt:   r.CreatedAt.Format("2006-01-02 15:04:05"),
			WindowID:    r.WindowID,
			WindowName:  r.WindowName,
			CanteenName: canteenDB.CanteenNames[r.CanteenID],
			CampusName:  canteenDB.CampusNames[r.CampusID],
		}
	}
	return total, rows, nil
}

// Random 随机获取已通过的评论
func (s *CommentService) Random(ctx context.Context, limit int) ([]RandomCommentVO, error) {
	if limit < 1 {
		limit = 5
	}

	rows, err := s.repo.Random(ctx, limit)
	if err != nil {
		return nil, err
	}

	userIDs := make([]int, len(rows))
	for i, r := range rows {
		userIDs[i] = r.UserID
	}
	userMap, _ := userDB.GetUsersByIDs(ctx, userIDs)

	result := make([]RandomCommentVO, len(rows))
	for i, r := range rows {
		username := "匿名用户"
		if u, ok := userMap[r.UserID]; ok {
			username = u.Username
		}
		result[i] = RandomCommentVO{
			ID:          r.ID,
			Content:     r.Content,
			Username:    username,
			WindowID:    r.WindowID,
			WindowName:  r.WindowName,
			CanteenName: canteenDB.CanteenNames[r.CanteenID],
			CampusName:  canteenDB.CampusNames[r.CampusID],
			CreatedAt:   r.CreatedAt,
		}
	}
	return result, nil
}
