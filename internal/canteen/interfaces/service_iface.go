package interfaces

import (
	"context"

	"github.com/domye/campus/internal/canteen/application"
	"github.com/domye/campus/internal/canteen/domain"
	"github.com/domye/campus/pkg/httputil"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	commentDB "github.com/domye/campus/storage/database/comment"
)

// service 食堂管理业务服务的消费方接口。
type service interface {
	ListDishes(ctx context.Context, q *application.DishQuery) (*httputil.PaginatedRows, error)
	CreateDish(ctx context.Context, req *application.CreateDishRequest) (*canteenDB.Dish, error)
	BatchCreateDishes(ctx context.Context, req *application.BatchCreateDishRequest) (int, error)
	UpdateDish(ctx context.Context, id int, data map[string]any) error
	DeleteDish(ctx context.Context, id int) error
	Compare(ctx context.Context, q *application.CompareQuery) (*domain.CompareResponse, error)
	ListCategories(ctx context.Context) ([]canteenDB.DishCategory, error)
	CreateCategory(ctx context.Context, req *application.CreateCategoryRequest) (*canteenDB.DishCategory, error)
	UpdateCategory(ctx context.Context, id int, data map[string]any) error
	DeleteCategory(ctx context.Context, id int) error
	ListWindows(ctx context.Context, q *application.WindowQuery) (*httputil.PaginatedRows, error)
	CreateWindow(ctx context.Context, req *application.CreateWindowRequest) (*canteenDB.Window, error)
	UpdateWindow(ctx context.Context, id int, data map[string]any) error
	DeleteWindow(ctx context.Context, id int) error
}

// commentService 食堂评论业务服务的消费方接口。
type commentService interface {
	Create(ctx context.Context, windowID, userID int, content string) (*commentDB.Comment, error)
	ListByWindow(ctx context.Context, windowID, page, size, currentUserID int) (int64, []application.CommentVO, error)
	Delete(ctx context.Context, commentID, userID int) error
	AdminDelete(ctx context.Context, commentID int) error
	AdminApprove(ctx context.Context, commentID int, status int) error
	AdminList(ctx context.Context, page, size int, statusFilter string) (int64, []application.CommentAdminListRow, error)
	Random(ctx context.Context, limit int) ([]application.CommentRandomVO, error)
}
