package canteen

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

// ---------- 查询结果类型 ----------

// DishRow 菜品查询结果（含关联名称）
type DishRow struct {
	Dish
	WindowName   string `json:"window_name" gorm:"column:window_name"`
	CategoryName string `json:"category_name" gorm:"column:category_name"`
	CanteenID    int    `json:"canteen_id" gorm:"column:canteen_id"`
}

// CompareStats 比价聚合统计
type CompareStats struct {
	Count    int64
	MinPrice float64
	MaxPrice float64
}

// ---------- Repo ----------

type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo {
	return &Repo{db: db}
}

// ---------- 窗口 ----------

// ListWindows 分页查询窗口
func (r *Repo) ListWindows(ctx context.Context, campusID, canteenID int, keyword string, page, size int) (total int64, windows []Window, err error) {
	query := r.db.WithContext(ctx).Model(&Window{})
	if campusID > 0 {
		query = query.Where("campus_id = ?", campusID)
	}
	if canteenID > 0 {
		query = query.Where("canteen_id = ?", canteenID)
	}
	if keyword != "" {
		query = query.Where("name ILIKE ?", "%"+keyword+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	err = query.Order("id asc").Offset((page - 1) * size).Limit(size).Find(&windows).Error
	return
}

func (r *Repo) GetWindowByID(ctx context.Context, id int) (*Window, error) {
	var w Window
	if err := r.db.WithContext(ctx).First(&w, id).Error; err != nil {
		return nil, err
	}
	return &w, nil
}

func (r *Repo) CreateWindow(ctx context.Context, w *Window) error {
	return r.db.WithContext(ctx).Create(w).Error
}

func (r *Repo) UpdateWindow(ctx context.Context, id int, data map[string]any) error {
	return r.db.WithContext(ctx).Model(&Window{}).Where("id = ?", id).Updates(data).Error
}

func (r *Repo) DeleteWindow(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&Window{}, id).Error
}

// ---------- 分类 ----------

func (r *Repo) ListCategories(ctx context.Context) ([]DishCategory, error) {
	var list []DishCategory
	err := r.db.WithContext(ctx).Order("sort_order asc, id asc").Find(&list).Error
	return list, err
}

func (r *Repo) CreateCategory(ctx context.Context, c *DishCategory) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *Repo) UpdateCategory(ctx context.Context, id int, data map[string]any) error {
	return r.db.WithContext(ctx).Model(&DishCategory{}).Where("id = ?", id).Updates(data).Error
}

func (r *Repo) DeleteCategory(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&DishCategory{}, id).Error
}

// ---------- 菜品 ----------

// buildDishFilter 构建菜品查询的 WHERE 条件
func (r *Repo) buildDishFilter(tx *gorm.DB, campusID, canteenID, windowID, categoryID int, keyword string, priceMin, priceMax float64, status int) *gorm.DB {
	if campusID > 0 {
		tx = tx.Where("windows.campus_id = ?", campusID)
	}
	if canteenID > 0 {
		tx = tx.Where("windows.canteen_id = ?", canteenID)
	}
	if windowID > 0 {
		tx = tx.Where("dishes.window_id = ?", windowID)
	}
	if categoryID > 0 {
		tx = tx.Where("dishes.category_id = ?", categoryID)
	}
	if keyword != "" {
		tx = tx.Where("dishes.name ILIKE ?", "%"+keyword+"%")
	}
	if priceMin > 0 {
		tx = tx.Where("dishes.price >= ?", priceMin)
	}
	if priceMax > 0 {
		tx = tx.Where("dishes.price <= ?", priceMax)
	}
	if status > 0 {
		tx = tx.Where("dishes.status = ?", status)
	}
	return tx
}

// ListDishes 分页查询菜品（含窗口名、分类名、所属食堂）
func (r *Repo) ListDishes(ctx context.Context, campusID, canteenID, windowID, categoryID int, keyword string, priceMin, priceMax float64, status int, page, size int) (total int64, rows []DishRow, err error) {
	// count 仅需 JOIN windows（用于 campus_id/canteen_id 过滤），无需 dish_categories
	countQuery := r.db.WithContext(ctx).Table("dishes").
		Joins("LEFT JOIN windows ON windows.id = dishes.window_id")
	countQuery = r.buildDishFilter(countQuery, campusID, canteenID, windowID, categoryID, keyword, priceMin, priceMax, status)

	if err := countQuery.Count(&total).Error; err != nil {
		return 0, nil, err
	}

	// data 查询需要完整 JOIN 获取关联名称
	dataQuery := r.db.WithContext(ctx).Table("dishes").
		Select(`dishes.*, windows.name as window_name, windows.canteen_id,
			dish_categories.name as category_name`).
		Joins("LEFT JOIN windows ON windows.id = dishes.window_id").
		Joins("LEFT JOIN dish_categories ON dish_categories.id = dishes.category_id")
	dataQuery = r.buildDishFilter(dataQuery, campusID, canteenID, windowID, categoryID, keyword, priceMin, priceMax, status)

	err = dataQuery.Order("dishes.id asc").Offset((page - 1) * size).Limit(size).Scan(&rows).Error
	return
}

func (r *Repo) CreateDish(ctx context.Context, d *Dish) error {
	return r.db.WithContext(ctx).Create(d).Error
}

func (r *Repo) BatchCreateDishes(ctx context.Context, dishes []Dish) error {
	if len(dishes) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(dishes, 100).Error
}

func (r *Repo) UpdateDish(ctx context.Context, id int, data map[string]any) error {
	return r.db.WithContext(ctx).Model(&Dish{}).Where("id = ?", id).Updates(data).Error
}

func (r *Repo) DeleteDish(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&Dish{}, id).Error
}

// ---------- 比价 ----------

// buildCompareFilter 构建比价 WHERE 条件
func (r *Repo) buildCompareFilter(tx *gorm.DB, campusID, canteenID, categoryID int, keyword string) *gorm.DB {
	tx = tx.Where("dishes.status = 1")
	if campusID > 0 {
		tx = tx.Where("windows.campus_id = ?", campusID)
	}
	if canteenID > 0 {
		tx = tx.Where("windows.canteen_id = ?", canteenID)
	}
	if categoryID > 0 {
		tx = tx.Where("dishes.category_id = ?", categoryID)
	}
	if keyword != "" {
		tx = tx.Where("dishes.name ILIKE ?", "%"+keyword+"%")
	}
	return tx
}

// GetCompareStats 获取比价聚合统计
func (r *Repo) GetCompareStats(ctx context.Context, campusID, canteenID, categoryID int, keyword string) (CompareStats, error) {
	var sr struct {
		Count    int64   `gorm:"column:count"`
		MinPrice float64 `gorm:"column:min_price"`
		MaxPrice float64 `gorm:"column:max_price"`
	}
	if err := r.db.WithContext(ctx).Table("dishes").
		Select(`COUNT(*) as count,
			COALESCE(MIN(dishes.price),0) as min_price,
			COALESCE(MAX(dishes.price),0) as max_price`).
		Joins("LEFT JOIN windows ON windows.id = dishes.window_id").
		Scopes(func(tx *gorm.DB) *gorm.DB { return r.buildCompareFilter(tx, campusID, canteenID, categoryID, keyword) }).
		Scan(&sr).Error; err != nil {
		return CompareStats{}, fmt.Errorf("查询比价聚合失败: %w", err)
	}
	return CompareStats{
		Count:    sr.Count,
		MinPrice: sr.MinPrice,
		MaxPrice: sr.MaxPrice,
	}, nil
}

// CompareDishes 获取比价分页数据
func (r *Repo) CompareDishes(ctx context.Context, campusID, canteenID, categoryID int, keyword string, page, size int, order string) ([]DishRow, error) {
	var rows []DishRow
	if err := r.db.WithContext(ctx).Table("dishes").
		Select(`dishes.*, windows.name as window_name, windows.canteen_id,
			dish_categories.name as category_name`).
		Joins("LEFT JOIN windows ON windows.id = dishes.window_id").
		Joins("LEFT JOIN dish_categories ON dish_categories.id = dishes.category_id").
		Scopes(func(tx *gorm.DB) *gorm.DB { return r.buildCompareFilter(tx, campusID, canteenID, categoryID, keyword) }).
		Order(order).
		Offset((page - 1) * size).
		Limit(size).
		Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("查询比价数据失败: %w", err)
	}
	return rows, nil
}
