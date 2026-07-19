package campusmap

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
)

// PlaceFilter 地点的查询过滤条件
type PlaceFilter struct {
	CampusID, CategoryID int    // 按校区 / 分类筛选
	Keyword, Status      string // 关键词模糊搜索 / 状态筛选
	Page, Size           int    // 分页
	MinLat, MaxLat       float64 // 纬度范围
	MinLng, MaxLng       float64 // 经度范围
}

// Repo 校园地图数据库操作层
type Repo struct{ db *gorm.DB }

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

// ListCategories 获取分类列表，publishedOnly=true 只返回已发布的
func (r *Repo) ListCategories(ctx context.Context, publishedOnly bool) ([]Category, error) {
	var rows []Category
	q := r.db.WithContext(ctx).Order("sort_order asc, id asc")
	if publishedOnly {
		q = q.Where("status = ?", StatusPublished)
	}
	return rows, q.Find(&rows).Error
}

// GetCategory 根据 ID 获取单个分类
func (r *Repo) GetCategory(ctx context.Context, id int) (*Category, error) {
	var row Category
	if err := r.db.WithContext(ctx).First(&row, id).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// SaveCategory 创建或更新分类（主键存在则更新）
func (r *Repo) SaveCategory(ctx context.Context, row *Category) error {
	return r.db.WithContext(ctx).Save(row).Error
}

// DeleteCategory 软删除分类
func (r *Repo) DeleteCategory(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&Category{}, id).Error
}

// placeQuery 构建地点查询的 GORM 链，支持复合过滤
// 注意：关键词搜索使用 LIKE，name/description 上有常规索引可部分利用
func (r *Repo) placeQuery(ctx context.Context, f PlaceFilter) *gorm.DB {
	q := r.db.WithContext(ctx).Model(&Place{})
	if f.CampusID > 0 {
		q = q.Where("campus_id = ?", f.CampusID)
	}
	if f.CategoryID > 0 {
		q = q.Where("category_id = ?", f.CategoryID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if keyword := strings.TrimSpace(f.Keyword); keyword != "" {
		pattern := "%" + strings.ToLower(keyword) + "%"
		q = q.Where("LOWER(name) LIKE ? OR LOWER(description) LIKE ?", pattern, pattern)
	}
	if f.MinLat != 0 || f.MaxLat != 0 || f.MinLng != 0 || f.MaxLng != 0 {
		q = q.Where("latitude BETWEEN ? AND ? AND longitude BETWEEN ? AND ?", f.MinLat, f.MaxLat, f.MinLng, f.MaxLng)
	}
	return q
}

// ListPlaces 分页查询地点列表，返回总数和当前页数据
func (r *Repo) ListPlaces(ctx context.Context, f PlaceFilter) (int64, []Place, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Size < 1 {
		f.Size = 20
	}
	if f.Size > 500 {
		f.Size = 500
	}
	q := r.placeQuery(ctx, f)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	var rows []Place
	err := q.Preload("Category").
		Order("sort_order asc, id asc").Offset((f.Page - 1) * f.Size).Limit(f.Size).Find(&rows).Error
	return total, rows, err
}

// GetPlace 根据 ID 获取单个地点，publishedOnly=true 时仅返回已发布的
func (r *Repo) GetPlace(ctx context.Context, id int, publishedOnly bool) (*Place, error) {
	var row Place
	q := r.db.WithContext(ctx).Preload("Category").Where("id = ?", id)
	if publishedOnly {
		q = q.Where("status = ?", StatusPublished)
	}
	if err := q.First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// SavePlace 创建或更新地点（主键存在则更新）
func (r *Repo) SavePlace(ctx context.Context, row *Place) error {
	return r.db.WithContext(ctx).Save(row).Error
}

// DeletePlace 软删除地点
func (r *Repo) DeletePlace(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&Place{}, id).Error
}

// IncrementViews 增加地点浏览次数（仅对已发布地点生效）
func (r *Repo) IncrementViews(ctx context.Context, id int) error {
	result := r.db.WithContext(ctx).Model(&Place{}).Where("id = ? AND status = ?", id, StatusPublished).
		UpdateColumn("view_count", gorm.Expr("view_count + 1"))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Trending 获取热门地点列表（按浏览次数降序，用于首页推荐）
func (r *Repo) Trending(ctx context.Context, campusID, limit int) ([]Place, error) {
	if limit < 1 || limit > 20 {
		limit = 8
	}
	var rows []Place
	q := r.db.WithContext(ctx).Where("status = ?", StatusPublished)
	if campusID > 0 {
		q = q.Where("campus_id = ?", campusID)
	}
	err := q.Preload("Category").
		Order("view_count desc, sort_order asc, id asc").Limit(limit).Find(&rows).Error
	return rows, err
}

// IsNotFound 判断错误是否为 GORM 记录未找到
func IsNotFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }
