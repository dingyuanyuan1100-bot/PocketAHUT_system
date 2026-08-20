package comment

import (
	"context"
	"math/rand"
	"strconv"
	"gorm.io/gorm"
)


// AdminCommentRow 管理后台评论列表查询行
type AdminCommentRow struct {
	Comment
	WindowName string `gorm:"column:window_name"`
	CanteenID  int    `gorm:"column:canteen_id"`
	CampusID   int    `gorm:"column:campus_id"`
}

// RandomCommentRow 随机评论查询行
type RandomCommentRow struct {
	Comment
	WindowName string `gorm:"column:window_name"`
	CanteenID  int    `gorm:"column:canteen_id"`
	CampusID   int    `gorm:"column:campus_id"`
}

type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo {
	return &Repo{db: db}
}

// Create 创建评论
func (r *Repo) Create(ctx context.Context, c *Comment) error {
	return r.db.WithContext(ctx).Create(c).Error
}

// ListByWindow 按窗口查询已通过评论（分页）
func (r *Repo) ListByWindow(ctx context.Context, windowID, page, size int) (total int64, comments []Comment, err error) {
	query := r.db.WithContext(ctx).Model(&Comment{}).
		Where("window_id = ? AND status = ?", windowID, CommentStatusApproved)

	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	err = query.Order("created_at desc").
		Offset((page - 1) * size).Limit(size).
		Find(&comments).Error
	return
}

// Delete 删除评论（校验用户）
func (r *Repo) Delete(ctx context.Context, commentID, userID int) (int64, error) {
	result := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", commentID, userID).Delete(&Comment{})
	return result.RowsAffected, result.Error
}

// DeleteByID 管理员删除评论
func (r *Repo) DeleteByID(ctx context.Context, commentID int) (int64, error) {
	result := r.db.WithContext(ctx).Delete(&Comment{}, commentID)
	return result.RowsAffected, result.Error
}

// Approve 审核评论（待审核 → 通过/拒绝）
func (r *Repo) Approve(ctx context.Context, commentID, status int) (int64, error) {
	result := r.db.WithContext(ctx).Model(&Comment{}).
		Where("id = ? AND status = ?", commentID, CommentStatusPending).
		Update("status", status)
	return result.RowsAffected, result.Error
}

// applyStatusFilter 按 statusFilter 条件过滤（非空且为合法数字时生效）。
// 使用 comments. 前缀避免与 JOIN 表的 status 列歧义。
func applyStatusFilter(q *gorm.DB, statusFilter string) *gorm.DB {
	if v, e := strconv.Atoi(statusFilter); e == nil {
		return q.Where("comments.status = ?", v)
	}
	return q
}

// AdminCount 管理后台评论计数
func (r *Repo) AdminCount(ctx context.Context, statusFilter string) (int64, error) {
	var total int64
	err := applyStatusFilter(r.db.WithContext(ctx).Model(&Comment{}), statusFilter).Count(&total).Error
	return total, err
}

// AdminList 管理后台评论列表
func (r *Repo) AdminList(ctx context.Context, statusFilter string, page, size int) ([]AdminCommentRow, error) {
	dataQ := r.db.WithContext(ctx).Table("comments").
		Select(`comments.*, windows.name as window_name, windows.canteen_id, windows.campus_id`).
		Joins("LEFT JOIN windows ON windows.id = comments.window_id")
	dataQ = applyStatusFilter(dataQ, statusFilter)
	var rows []AdminCommentRow
	err := dataQ.Order("comments.created_at desc").
		Offset((page - 1) * size).Limit(size).
		Scan(&rows).Error
	return rows, err
}

// Random 随机获取已通过评论
// 使用随机偏移量分页，避免 ORDER BY RANDOM() 全表排序
func (r *Repo) Random(ctx context.Context, limit int) ([]RandomCommentRow, error) {
	// 1. 统计符合条件的评论总数
	var total int64
	countQuery := r.db.WithContext(ctx).Model(&Comment{}).
		Joins("LEFT JOIN windows ON windows.id = comments.window_id").
		Where("windows.id IS NOT NULL AND comments.status = ?", CommentStatusApproved)
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, err
	}
	if total == 0 {
		return []RandomCommentRow{}, nil
	}

	// 2. 随机选择一个起始偏移量
	offset := 0
	if total > int64(limit) {
		offset = rand.Intn(int(total) - limit)
	}

	// 3. 从偏移量开始取连续 limit 条
	var rows []RandomCommentRow
	err := r.db.WithContext(ctx).Table("comments").
		Select(`comments.*, windows.name as window_name, windows.canteen_id, windows.campus_id`).
		Joins("LEFT JOIN windows ON windows.id = comments.window_id").
		Where("windows.id IS NOT NULL AND comments.status = ?", CommentStatusApproved).
		Order("comments.id asc").
		Offset(offset).
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []RandomCommentRow{}
	}
	return rows, nil
}

// GetByID 根据 ID 获取评论
func (r *Repo) GetByID(ctx context.Context, id int) (*Comment, error) {
	var c Comment
	if err := r.db.WithContext(ctx).First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}
