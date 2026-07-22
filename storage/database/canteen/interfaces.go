package canteen

import (
	"context"
)

// RepoInterface 食堂 DB 仓库接口。
type RepoInterface interface {
	ListWindows(ctx context.Context, campusID, canteenID int, keyword string, page, size int) (total int64, windows []Window, err error)
	GetWindowByID(ctx context.Context, id int) (*Window, error)
	CreateWindow(ctx context.Context, w *Window) error
	UpdateWindow(ctx context.Context, id int, data map[string]any) error
	DeleteWindow(ctx context.Context, id int) error

	ListCategories(ctx context.Context) ([]DishCategory, error)
	CreateCategory(ctx context.Context, c *DishCategory) error
	UpdateCategory(ctx context.Context, id int, data map[string]any) error
	DeleteCategory(ctx context.Context, id int) error

	ListDishes(ctx context.Context, campusID, canteenID, windowID, categoryID int, keyword string, priceMin, priceMax float64, status int, page, size int) (total int64, rows []DishRow, err error)
	CreateDish(ctx context.Context, d *Dish) error
	BatchCreateDishes(ctx context.Context, dishes []Dish) error
	UpdateDish(ctx context.Context, id int, data map[string]any) error
	DeleteDish(ctx context.Context, id int) error

	GetCompareStats(ctx context.Context, campusID, canteenID, categoryID int, keyword string) (CompareStats, error)
	CompareDishes(ctx context.Context, campusID, canteenID, categoryID int, keyword string, page, size int, order string) ([]DishRow, error)
}
