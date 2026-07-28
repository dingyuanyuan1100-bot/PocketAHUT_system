package campusmap

import "context"

// RepoInterface 校园地图 DB 仓库接口。
type RepoInterface interface {
	ListCategories(ctx context.Context, publishedOnly bool) ([]Category, error)
	SaveCategory(ctx context.Context, row *Category) error
	DeleteCategory(ctx context.Context, id int) error
	ListPlaces(ctx context.Context, f PlaceFilter) (int64, []Place, error)
	GetPlace(ctx context.Context, id int, publishedOnly bool) (*Place, error)
	SavePlace(ctx context.Context, row *Place) error
	DeletePlace(ctx context.Context, id int) error
	IncrementViews(ctx context.Context, id int) error
	Trending(ctx context.Context, campusID, limit int) ([]Place, error)
}
