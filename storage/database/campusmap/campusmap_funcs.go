package campusmap

import "context"

func ListCampuses(ctx context.Context, published bool) ([]Campus, error) {
	return Default.ListCampuses(ctx, published)
}
func GetCampus(ctx context.Context, id int, published bool) (*Campus, error) {
	return Default.GetCampus(ctx, id, published)
}
func SaveCampus(ctx context.Context, row *Campus) error { return Default.SaveCampus(ctx, row) }
func DeleteCampus(ctx context.Context, id int) error    { return Default.DeleteCampus(ctx, id) }
func ListCategories(ctx context.Context, published bool) ([]Category, error) {
	return Default.ListCategories(ctx, published)
}
func GetCategory(ctx context.Context, id int) (*Category, error) { return Default.GetCategory(ctx, id) }
func SaveCategory(ctx context.Context, row *Category) error      { return Default.SaveCategory(ctx, row) }
func DeleteCategory(ctx context.Context, id int) error           { return Default.DeleteCategory(ctx, id) }
func ListPlaces(ctx context.Context, f PlaceFilter) (int64, []Place, error) {
	return Default.ListPlaces(ctx, f)
}
func GetPlace(ctx context.Context, id int, published bool) (*Place, error) {
	return Default.GetPlace(ctx, id, published)
}
func SavePlace(ctx context.Context, row *Place) error { return Default.SavePlace(ctx, row) }
func BatchCreatePlaces(ctx context.Context, rows []Place) error {
	return Default.BatchCreatePlaces(ctx, rows)
}
func DeletePlace(ctx context.Context, id int) error    { return Default.DeletePlace(ctx, id) }
func IncrementViews(ctx context.Context, id int) error { return Default.IncrementViews(ctx, id) }
func Trending(ctx context.Context, campusID, limit int) ([]Place, error) {
	return Default.Trending(ctx, campusID, limit)
}
