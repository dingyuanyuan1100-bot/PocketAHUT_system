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

// PlaceRow 带窗口函数计数的地点行
// 由 ListPlaces 使用，通过 COUNT(*) OVER() 避免独立 Count 查询
type PlaceRow struct {
	Place
	TotalCount int64 `json:"-"`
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

// SaveCategory 创建或更新分类
func (r *Repo) SaveCategory(ctx context.Context, row *Category) error {
	if row.ID == 0 {
		return r.db.WithContext(ctx).Create(row).Error
	}
	return r.db.WithContext(ctx).Model(row).Updates(map[string]interface{}{
		"name":       row.Name,
		"icon":       row.Icon,
		"color":      row.Color,
		"sort_order": row.SortOrder,
		"status":     row.Status,
	}).Error
}

// DeleteCategory 软删除分类
func (r *Repo) DeleteCategory(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&Category{}, id).Error
}

// placeScope 返回地点过滤的 GORM scope 函数
func (r *Repo) placeScope(f PlaceFilter) func(db *gorm.DB) *gorm.DB {
	return func(tx *gorm.DB) *gorm.DB {
		if f.CampusID > 0 {
			tx = tx.Where("map_places.campus_id = ?", f.CampusID)
		}
		if f.CategoryID > 0 {
			tx = tx.Where("map_places.category_id = ?", f.CategoryID)
		}
		if f.Status != "" {
			tx = tx.Where("map_places.status = ?", f.Status)
		}
		if keyword := strings.TrimSpace(f.Keyword); keyword != "" {
			pattern := "%" + keyword + "%"
			tx = tx.Where("map_places.name ILIKE ? OR map_places.description ILIKE ?", pattern, pattern)
		}
		if f.MinLat != 0 || f.MaxLat != 0 || f.MinLng != 0 || f.MaxLng != 0 {
			tx = tx.Where("map_places.latitude BETWEEN ? AND ? AND map_places.longitude BETWEEN ? AND ?", f.MinLat, f.MaxLat, f.MinLng, f.MaxLng)
		}
		return tx
	}
}

// ListPlaces 分页查询地点列表（使用窗口函数一次查询返回数据和总数）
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
	var rows []PlaceRow
	err := r.db.WithContext(ctx).Table("map_places").
		Select(`map_places.*,
			Category.id as "Category__id",
			Category.name as "Category__name",
			Category.icon as "Category__icon",
			Category.color as "Category__color",
			Category.sort_order as "Category__sort_order",
			Category.status as "Category__status",
			COUNT(*) OVER() as total_count`).
		Joins("LEFT JOIN map_categories Category ON Category.id = map_places.category_id").
		Scopes(r.placeScope(f)).
		Order("map_places.sort_order asc, map_places.id asc").
		Offset((f.Page - 1) * f.Size).Limit(f.Size).
		Scan(&rows).Error
	if err != nil {
		return 0, nil, err
	}
	if len(rows) == 0 {
		return 0, nil, nil
	}
	total := rows[0].TotalCount
	places := make([]Place, len(rows))
	for i, row := range rows {
		places[i] = row.Place
	}
	return total, places, nil
}

// GetPlace 根据 ID 获取单个地点，publishedOnly=true 时仅返回已发布的
func (r *Repo) GetPlace(ctx context.Context, id int, publishedOnly bool) (*Place, error) {
	var row Place
	q := r.db.WithContext(ctx).Joins("Category").Where("map_places.id = ?", id)
	if publishedOnly {
		q = q.Where("map_places.status = ?", StatusPublished)
	}
	if err := q.First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// SavePlace 创建或更新地点
func (r *Repo) SavePlace(ctx context.Context, row *Place) error {
	if row.ID == 0 {
		return r.db.WithContext(ctx).Create(row).Error
	}
	return r.db.WithContext(ctx).Model(row).Updates(map[string]interface{}{
		"campus_id":   row.CampusID,
		"category_id": row.CategoryID,
		"name":        row.Name,
		"aliases":     row.Aliases,
		"description": row.Description,
		"latitude":    row.Latitude,
		"longitude":   row.Longitude,
		"image_url":   row.ImageURL,
		"status":      row.Status,
	}).Error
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
	q := r.db.WithContext(ctx).Where("map_places.status = ?", StatusPublished)
	if campusID > 0 {
		q = q.Where("map_places.campus_id = ?", campusID)
	}
	err := q.Joins("Category").
		Order("view_count desc, map_places.sort_order asc, map_places.id asc").Limit(limit).Find(&rows).Error
	return rows, err
}

// IsNotFound 判断错误是否为 GORM 记录未找到
func IsNotFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }
