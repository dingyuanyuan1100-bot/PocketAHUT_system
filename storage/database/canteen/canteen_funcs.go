package canteen

import "context"

// ---------- 包级便捷函数（委托到 Default） ----------

func ListWindows(ctx context.Context, campusID, canteenID int, keyword string, page, size int) (total int64, windows []Window, err error) {
	return Default.ListWindows(ctx, campusID, canteenID, keyword, page, size)
}

func CreateWindow(ctx context.Context, w *Window) error {
	return Default.CreateWindow(ctx, w)
}

func UpdateWindow(ctx context.Context, id int, data map[string]any) error {
	return Default.UpdateWindow(ctx, id, data)
}

func DeleteWindow(ctx context.Context, id int) error {
	return Default.DeleteWindow(ctx, id)
}

func ListCategories(ctx context.Context) ([]DishCategory, error) {
	return Default.ListCategories(ctx)
}

func CreateCategory(ctx context.Context, c *DishCategory) error {
	return Default.CreateCategory(ctx, c)
}

func UpdateCategory(ctx context.Context, id int, data map[string]any) error {
	return Default.UpdateCategory(ctx, id, data)
}

func DeleteCategory(ctx context.Context, id int) error {
	return Default.DeleteCategory(ctx, id)
}

func ListDishes(ctx context.Context, campusID, canteenID, windowID, categoryID int, keyword string, priceMin, priceMax float64, status int, page, size int) (total int64, rows []DishRow, err error) {
	return Default.ListDishes(ctx, campusID, canteenID, windowID, categoryID, keyword, priceMin, priceMax, status, page, size)
}

func CreateDish(ctx context.Context, d *Dish) error {
	return Default.CreateDish(ctx, d)
}

func BatchCreateDishes(ctx context.Context, dishes []Dish) error {
	return Default.BatchCreateDishes(ctx, dishes)
}

func UpdateDish(ctx context.Context, id int, data map[string]any) error {
	return Default.UpdateDish(ctx, id, data)
}

func DeleteDish(ctx context.Context, id int) error {
	return Default.DeleteDish(ctx, id)
}

func GetCompareStats(ctx context.Context, campusID, canteenID, categoryID int, keyword string) (CompareStats, error) {
	return Default.GetCompareStats(ctx, campusID, canteenID, categoryID, keyword)
}

func CompareDishes(ctx context.Context, campusID, canteenID, categoryID int, keyword string, page, size int, order string) ([]DishRow, error) {
	return Default.CompareDishes(ctx, campusID, canteenID, categoryID, keyword, page, size, order)
}
