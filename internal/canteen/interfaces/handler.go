package interfaces

import (
	"context"

	"github.com/domye/campus/internal/canteen/application"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	commentDB "github.com/domye/campus/storage/database/comment"
	"github.com/gin-gonic/gin"
)

// ServiceInterface 食堂业务接口，便于测试 mock
type ServiceInterface interface {
	ListWindows(ctx context.Context, q *application.WindowQuery) (*apperror.PaginatedRows, error)
	CreateWindow(ctx context.Context, req *application.CreateWindowRequest) (*canteenDB.Window, error)
	UpdateWindow(ctx context.Context, id int, data map[string]any) error
	DeleteWindow(ctx context.Context, id int) error
	ListDishes(ctx context.Context, q *application.DishQuery) (*apperror.PaginatedRows, error)
	CreateDish(ctx context.Context, req *application.CreateDishRequest) (*canteenDB.Dish, error)
	BatchCreateDishes(ctx context.Context, req *application.BatchCreateDishRequest) (int, error)
	UpdateDish(ctx context.Context, id int, data map[string]any) error
	DeleteDish(ctx context.Context, id int) error
	Compare(ctx context.Context, q *application.CompareQuery) (*application.CompareResponse, error)
	ListCategories(ctx context.Context) ([]canteenDB.DishCategory, error)
	CreateCategory(ctx context.Context, req *application.CreateCategoryRequest) (*canteenDB.DishCategory, error)
	UpdateCategory(ctx context.Context, id int, data map[string]any) error
	DeleteCategory(ctx context.Context, id int) error
}

// CommentServiceInterface 评论业务接口，便于测试 mock
type CommentServiceInterface interface {
	Create(ctx context.Context, windowID, userID int, content string) (*commentDB.Comment, error)
	ListByWindow(ctx context.Context, windowID, page, size, currentUserID int) (total int64, list []application.CommentVO, err error)
	Delete(ctx context.Context, commentID, userID int) error
	AdminDelete(ctx context.Context, commentID int) error
	AdminApprove(ctx context.Context, commentID int, status int) error
	AdminList(ctx context.Context, page, size int, statusFilter string) (total int64, rows []application.CommentAdminListRow, err error)
	Random(ctx context.Context, limit int) ([]application.CommentRandomVO, error)
}

// Handler 食堂管理 HTTP 处理器
type Handler struct {
	svc ServiceInterface
}

// NewHandler 创建食堂管理处理器
func NewHandler(svc ServiceInterface) *Handler {
	return &Handler{svc: svc}
}

// bindUpdateMap 绑定 JSON 为字段映射并剔除 id（避免调用方覆盖路径 ID）。
// 返回 false 表示已写错误响应，调用方应直接 return。
func bindUpdateMap(c *gin.Context) (map[string]any, bool) {
	var data map[string]any
	if !httputil.BindJSON(c, &data) {
		return nil, false
	}
	delete(data, "id")
	return data, true
}
