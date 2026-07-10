package service

import (
	"context"
	"fmt"
	"strconv"
	"time"

	canteenDB "github.com/domye/campus/storage/database/canteen"
	commentDB "github.com/domye/campus/storage/database/comment"
	userDB "github.com/domye/campus/storage/database/user"
	"gorm.io/gorm"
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
	db *gorm.DB
}

func NewCommentService(db *gorm.DB) *CommentService {
	return &CommentService{db: db}
}

func (s *CommentService) Create(ctx context.Context, windowID, userID int, content string) (*commentDB.Comment, error) {
	if content == "" {
		return nil, fmt.Errorf("评论内容不能为空")
	}
	comment := &commentDB.Comment{
		WindowID: windowID,
		UserID:   userID,
		Content:  content,
		Status:   commentDB.CommentStatusPending,
	}
	if err := s.db.WithContext(ctx).Create(comment).Error; err != nil {
		return nil, fmt.Errorf("发表评论失败: %w", err)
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

	query := s.db.WithContext(ctx).Model(&commentDB.Comment{}).
		Where("window_id = ? AND status = ?", windowID, commentDB.CommentStatusApproved)

	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}

	var comments []commentDB.Comment
	if err := query.Order("created_at desc").
		Offset((page - 1) * size).Limit(size).
		Find(&comments).Error; err != nil {
		return 0, nil, err
	}

	list = make([]CommentVO, len(comments))
	// 批量加载用户名，避免 N+1 查询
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
	result := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", commentID, userID).Delete(&commentDB.Comment{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("评论不存在或无权删除")
	}
	return nil
}

func (s *CommentService) AdminDelete(ctx context.Context, commentID int) error {
	result := s.db.WithContext(ctx).Delete(&commentDB.Comment{}, commentID)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("评论不存在")
	}
	return nil
}

func (s *CommentService) AdminApprove(ctx context.Context, commentID int, status int) error {
	if status != commentDB.CommentStatusApproved && status != commentDB.CommentStatusRejected {
		return fmt.Errorf("无效的审核状态")
	}
	result := s.db.WithContext(ctx).Model(&commentDB.Comment{}).
		Where("id = ? AND status = ?", commentID, commentDB.CommentStatusPending).
		Update("status", status)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("评论不存在或已审核")
	}
	return nil
}

// AdminListVO 管理后台评论列表视图
// 本结构仅在 AdminList 内部使用，不暴露给外部包

type adminCommentRow struct {
	commentDB.Comment
	WindowName string `gorm:"column:window_name"`
	CanteenID  int    `gorm:"column:canteen_id"`
	CampusID   int    `gorm:"column:campus_id"`
}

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

	countQ := s.db.WithContext(ctx).Model(&commentDB.Comment{}).
		Joins("LEFT JOIN windows ON windows.id = comments.window_id")
	if v, e := strconv.Atoi(statusFilter); e == nil {
		countQ = countQ.Where("comments.status = ?", v)
	}
	if err := countQ.Count(&total).Error; err != nil {
		return 0, nil, err
	}

	var tmp []adminCommentRow
	dataQ := s.db.WithContext(ctx).Table("comments").
		Select(`comments.*, windows.name as window_name, windows.canteen_id, windows.campus_id`).
		Joins("LEFT JOIN windows ON windows.id = comments.window_id")
	if v, e := strconv.Atoi(statusFilter); e == nil {
		dataQ = dataQ.Where("comments.status = ?", v)
	}
	if err := dataQ.Order("comments.created_at desc").Offset((page - 1) * size).Limit(size).Scan(&tmp).Error; err != nil {
		return 0, nil, err
	}

	// 批量加载用户名，避免 N+1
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

func (s *CommentService) Random(ctx context.Context, limit int) ([]RandomCommentVO, error) {
	if limit < 1 {
		limit = 5
	}

	type row struct {
		commentDB.Comment
		WindowName string `gorm:"column:window_name"`
		CanteenID  int    `gorm:"column:canteen_id"`
		CampusID   int    `gorm:"column:campus_id"`
	}

	var rows []row
	if err := s.db.WithContext(ctx).Table("comments").
		Select(`comments.*, windows.name as window_name, windows.canteen_id, windows.campus_id`).
		Joins("LEFT JOIN windows ON windows.id = comments.window_id").
		Where("windows.id IS NOT NULL AND comments.status = ?", commentDB.CommentStatusApproved).
		Order("RANDOM()").
		Limit(limit).
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	result := make([]RandomCommentVO, len(rows))
	// 批量加载用户名，避免 N+1 查询
	userIDs := make([]int, len(rows))
	for i, r := range rows {
		userIDs[i] = r.UserID
	}
	userMap, _ := userDB.GetUsersByIDs(ctx, userIDs)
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


