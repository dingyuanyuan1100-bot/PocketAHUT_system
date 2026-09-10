package interfaces

import (
	"context"

	"github.com/domye/campus/internal/campusmap/application"
	campusmapDB "github.com/domye/campus/storage/database/campusmap"
)

// service 校园地图业务服务的消费方接口。
type service interface {
	Bootstrap(ctx context.Context) (*application.BootstrapVO, error)
	ListCategories(ctx context.Context) ([]application.CategoryVO, error)
	SaveCategory(ctx context.Context, req *application.SaveCategoryRequest) (*application.CategoryVO, error)
	DeleteCategory(ctx context.Context, id int) error
	ListPlaces(ctx context.Context, f application.PlaceFilter, public bool) (*application.PlaceListVO, error)
	GetPlaceByID(ctx context.Context, id int, public bool) (*campusmapDB.Place, error)
	SavePlace(ctx context.Context, req *application.SavePlaceRequest) (*campusmapDB.Place, error)
	DeletePlace(ctx context.Context, id int) error
	Trending(ctx context.Context, campusID, limit int) ([]application.PlaceSummaryVO, error)
}
