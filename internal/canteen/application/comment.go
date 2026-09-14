package application

import (
	"context"
	"errors"
	"github.com/domye/campus/pkg/dbutil"
	"time"

	"github.com/domye/campus/pkg/constants"

	canteenDB "github.com/domye/campus/storage/database/canteen"
	commentDB "github.com/domye/campus/storage/database/comment"
	userDB "github.com/domye/campus/storage/database/user"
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
	ErrCommentNotFound = errors.New("资源不存在")
	ErrContentEmpty    = errors.New("评论内容不能为空")
)

// ---------- CommentService ----------

// CommentService 评论服务
type CommentService struct {
	dbRepo     commentDB.RepoInterface
	userRepo   userDB.UserRepoInterface
	windowRepo canteenDB.RepoInterface
}

// NewCommentService 创建评论服务
func NewCommentService(dbRepo commentDB.RepoInterface, userRepo userDB.UserRepoInterface, windowRepo canteenDB.RepoInterface) *CommentService {
	return &CommentService{dbRepo: dbRepo, userRepo: userRepo, windowRepo: windowRepo}
}

// resolveUsername 批量查询用户 ID → 用户名映射。
// 查询失败必须上抛：否则 DB 故障会被渲染成「匿名用户」，与真实匿名无法区分。
// 用户不在映射中（已注销等）仍由 lookupUsername 回退为默认名。
func (cs *CommentService) resolveUsername(ctx context.Context, userIDs []int) (map[int]string, error) {
	userMap, err := cs.userRepo.GetUsersByIDs(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	result := make(map[int]string, len(userIDs))
	for _, id := range userIDs {
		if u, ok := userMap[id]; ok {
			result[id] = u.Username
		}
	}
	return result, nil
}

const defaultUsername = "匿名用户"

// collectIDs 从任意结构体切片中提取 int 字段。
func collectIDs[T any](items []T, fn func(T) int) []int {
	ids := make([]int, len(items))
	for i, item := range items {
		ids[i] = fn(item)
	}
	return ids
}

// lookupUsername 从用户名映射中查找用户名，缺失返回默认值。
func lookupUsername(m map[int]string, userID int) string {
	if m == nil {
		return defaultUsername
	}
	if u, ok := m[userID]; ok {
		return u
	}
	return defaultUsername
}

// Create 发表评论
func (cs *CommentService) Create(ctx context.Context, windowID, userID int, content string) (*commentDB.Comment, error) {
	if content == "" {
		return nil, ErrContentEmpty
	}
	if _, err := cs.windowRepo.GetWindowByID(ctx, windowID); err != nil {
		if dbutil.IsNotFound(err) {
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
	total, comments, err := cs.dbRepo.ListByWindow(ctx, windowID, page, size)
	if err != nil {
		return 0, nil, err
	}

	list = make([]CommentVO, len(comments))
	userIDs := collectIDs(comments, func(c commentDB.Comment) int { return c.UserID })
	usernameMap, err := cs.resolveUsername(ctx, userIDs)
	if err != nil {
		return 0, nil, err
	}
	for i, c := range comments {
		list[i] = CommentVO{
			ID: c.ID, UserID: c.UserID,
			Username: lookupUsername(usernameMap, c.UserID),
			Content:  c.Content, Status: c.Status,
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
	total, err = cs.dbRepo.AdminCount(ctx, statusFilter)
	if err != nil {
		return 0, nil, err
	}

	tmp, err := cs.dbRepo.AdminList(ctx, statusFilter, page, size)
	if err != nil {
		return 0, nil, err
	}

	userIDs := collectIDs(tmp, func(r commentDB.AdminCommentRow) int { return r.UserID })
	usernameMap, err := cs.resolveUsername(ctx, userIDs)
	if err != nil {
		return 0, nil, err
	}

	rows = make([]CommentAdminListRow, len(tmp))
	for i, r := range tmp {
		rows[i] = CommentAdminListRow{
			ID: r.ID, UserID: r.UserID, Username: lookupUsername(usernameMap, r.UserID),
			Content: r.Content, Status: r.Status,
			CreatedAt: r.CreatedAt.Format(constants.TimeFormatDateTime),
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

	userIDs := collectIDs(rows, func(r commentDB.RandomCommentRow) int { return r.UserID })
	usernameMap, err := cs.resolveUsername(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	result := make([]CommentRandomVO, len(rows))
	for i, r := range rows {
		result[i] = CommentRandomVO{
			ID: r.ID, Content: r.Content, Username: lookupUsername(usernameMap, r.UserID),
			WindowID: r.WindowID, WindowName: r.WindowName,
			CanteenName: canteenDB.CanteenNames[r.CanteenID],
			CampusName:  canteenDB.CampusNames[r.CampusID],
			CreatedAt:   r.CreatedAt,
		}
	}
	return result, nil
}
