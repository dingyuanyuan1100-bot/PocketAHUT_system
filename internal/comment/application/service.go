package application

import (
	"context"
	"errors"
	"strconv"

	canteenDB "github.com/domye/campus/storage/database/canteen"
	commentDB "github.com/domye/campus/storage/database/comment"
	userDB "github.com/domye/campus/storage/database/user"
)

var ErrNotFound = errors.New("资源不存在")

// Service 评论服务
type Service struct {
	dbRepo   commentDB.RepoInterface
	userRepo userDB.UserRepoInterface
}

// NewService 创建评论服务
func NewService(dbRepo commentDB.RepoInterface, userRepo userDB.UserRepoInterface) *Service {
	return &Service{dbRepo: dbRepo, userRepo: userRepo}
}

// Create 发表评论
func (s *Service) Create(ctx context.Context, windowID, userID int, content string) (*commentDB.Comment, error) {
	if content == "" {
		return nil, strconv.ErrSyntax
	}
	comment := &commentDB.Comment{
		WindowID: windowID,
		UserID:   userID,
		Content:  content,
		Status:   commentDB.CommentStatusPending,
	}
	if err := s.dbRepo.Create(ctx, comment); err != nil {
		return nil, err
	}
	return comment, nil
}

// ListByWindow 获取窗口评论列表
func (s *Service) ListByWindow(ctx context.Context, windowID, page, size, currentUserID int) (total int64, list []VO, err error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	total, comments, err := s.dbRepo.ListByWindow(ctx, windowID, page, size)
	if err != nil {
		return 0, nil, err
	}

	list = make([]VO, len(comments))
	userIDs := make([]int, len(comments))
	for i, c := range comments {
		userIDs[i] = c.UserID
	}
	userMap, _ := s.userRepo.GetUsersByIDs(ctx, userIDs)
	for i, c := range comments {
		username := "匿名用户"
		if u, ok := userMap[c.UserID]; ok {
			username = u.Username
		}
		list[i] = VO{
			ID: c.ID, UserID: c.UserID, Username: username,
			Content: c.Content, Status: c.Status,
			CreatedAt: c.CreatedAt, IsOwner: c.UserID == currentUserID,
		}
	}
	return total, list, nil
}

// Delete 删除自己的评论
func (s *Service) Delete(ctx context.Context, commentID, userID int) error {
	affected, err := s.dbRepo.Delete(ctx, commentID, userID)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// AdminDelete 管理员删除评论
func (s *Service) AdminDelete(ctx context.Context, commentID int) error {
	affected, err := s.dbRepo.DeleteByID(ctx, commentID)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// AdminApprove 管理员审核评论
func (s *Service) AdminApprove(ctx context.Context, commentID int, status int) error {
	affected, err := s.dbRepo.Approve(ctx, commentID, status)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// AdminList 管理员评论列表
func (s *Service) AdminList(ctx context.Context, page, size int, statusFilter string) (total int64, rows []AdminListRow, err error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}

	total, err = s.dbRepo.AdminCount(ctx, statusFilter)
	if err != nil {
		return 0, nil, err
	}

	tmp, err := s.dbRepo.AdminList(ctx, statusFilter, page, size)
	if err != nil {
		return 0, nil, err
	}

	userIDs := make([]int, len(tmp))
	for i, r := range tmp {
		userIDs[i] = r.UserID
	}
	userMap, _ := s.userRepo.GetUsersByIDs(ctx, userIDs)

	rows = make([]AdminListRow, len(tmp))
	for i, r := range tmp {
		username := "匿名用户"
		if u, ok := userMap[r.UserID]; ok {
			username = u.Username
		}
		rows[i] = AdminListRow{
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
func (s *Service) Random(ctx context.Context, limit int) ([]RandomVO, error) {
	if limit < 1 {
		limit = 5
	}

	rows, err := s.dbRepo.Random(ctx, limit)
	if err != nil {
		return nil, err
	}

	userIDs := make([]int, len(rows))
	for i, r := range rows {
		userIDs[i] = r.UserID
	}
	userMap, _ := s.userRepo.GetUsersByIDs(ctx, userIDs)

	result := make([]RandomVO, len(rows))
	for i, r := range rows {
		username := "匿名用户"
		if u, ok := userMap[r.UserID]; ok {
			username = u.Username
		}
		result[i] = RandomVO{
			ID: r.ID, Content: r.Content, Username: username,
			WindowID: r.WindowID, WindowName: r.WindowName,
			CanteenName: canteenDB.CanteenNames[r.CanteenID],
			CampusName:  canteenDB.CampusNames[r.CampusID],
			CreatedAt:   r.CreatedAt,
		}
	}
	return result, nil
}
