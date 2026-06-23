package service

import (
	"math"

	"github.com/domye/campus/model"
	"github.com/domye/campus/types"
	"gorm.io/gorm"
)

type CafeteriaService struct {
	db *gorm.DB
}

func NewCafeteriaService() *CafeteriaService {
	return &CafeteriaService{db: model.GetDB()}
}

// ---------- 窗口 CRUD ----------

func (s *CafeteriaService) ListWindows(q *types.WindowQuery) (*types.PaginatedRows, error) {
	query := s.db.Model(&model.Window{})
	if q.CampusID > 0 {
		query = query.Where("campus_id = ?", q.CampusID)
	}
	if q.CafeteriaID > 0 {
		query = query.Where("cafeteria_id = ?", q.CafeteriaID)
	}
	if q.Keyword != "" {
		query = query.Where("name ILIKE ?", "%"+q.Keyword+"%")
	}
	var total int64
	query.Count(&total)

	var list []model.Window
	query.Order("id asc").Offset((q.Page - 1) * q.Size).Limit(q.Size).Find(&list)

	return &types.PaginatedRows{Total: total, Rows: list}, nil
}

func (s *CafeteriaService) CreateWindow(w *model.Window) error {
	return s.db.Create(w).Error
}

func (s *CafeteriaService) UpdateWindow(id int, data map[string]interface{}) error {
	return s.db.Model(&model.Window{}).Where("id = ?", id).Updates(data).Error
}

func (s *CafeteriaService) DeleteWindow(id int) error {
	return s.db.Delete(&model.Window{}, id).Error
}

// ---------- 分类 CRUD ----------

func (s *CafeteriaService) ListCategories() ([]model.DishCategory, error) {
	var list []model.DishCategory
	err := s.db.Order("sort_order asc, id asc").Find(&list).Error
	return list, err
}

func (s *CafeteriaService) CreateCategory(c *model.DishCategory) error {
	return s.db.Create(c).Error
}

func (s *CafeteriaService) UpdateCategory(id int, data map[string]interface{}) error {
	return s.db.Model(&model.DishCategory{}).Where("id = ?", id).Updates(data).Error
}

func (s *CafeteriaService) DeleteCategory(id int) error {
	return s.db.Delete(&model.DishCategory{}, id).Error
}

// ---------- 菜品 CRUD + 多条件查询 ----------

func (s *CafeteriaService) ListDishes(q *types.DishQuery) (*types.PaginatedRows, error) {
	query := s.db.Table("dishes").
		Select(`dishes.*, windows.name as window_name, windows.cafeteria_id,
			dish_categories.name as category_name`).
		Joins("LEFT JOIN windows ON windows.id = dishes.window_id").
		Joins("LEFT JOIN dish_categories ON dish_categories.id = dishes.category_id")

	if q.CampusID > 0 {
		query = query.Where("windows.campus_id = ?", q.CampusID)
	}
	if q.CafeteriaID > 0 {
		query = query.Where("windows.cafeteria_id = ?", q.CafeteriaID)
	}
	if q.WindowID > 0 {
		query = query.Where("dishes.window_id = ?", q.WindowID)
	}
	if q.CategoryID > 0 {
		query = query.Where("dishes.category_id = ?", q.CategoryID)
	}
	if q.Keyword != "" {
		var synonyms []string
		s.db.Model(&model.Synonym{}).
			Where("word ILIKE ? OR synonym ILIKE ?", "%"+q.Keyword+"%", "%"+q.Keyword+"%").
			Pluck("synonym", &synonyms)
		terms := append([]string{q.Keyword}, synonyms...)
		likeClause := ""
		args := make([]interface{}, 0)
		for i, t := range terms {
			if i > 0 {
				likeClause += " OR "
			}
			likeClause += "dishes.name ILIKE ?"
			args = append(args, "%"+t+"%")
		}
		query = query.Where("("+likeClause+")", args...)
	}
	if q.PriceMin > 0 {
		query = query.Where("dishes.price >= ?", q.PriceMin)
	}
	if q.PriceMax > 0 {
		query = query.Where("dishes.price <= ?", q.PriceMax)
	}
	if q.Status > 0 {
		query = query.Where("dishes.status = ?", q.Status)
	}

	var total int64
	query.Count(&total)

	// 临时结构接收数据（含 cafeteria_id 用于查食堂名）
	type dishRow struct {
		model.Dish
		WindowName   string `json:"window_name"`
		CategoryName string `json:"category_name"`
		CafeteriaID  int    `json:"cafeteria_id"`
	}
	var tmp []dishRow
	query.Order("dishes.id asc").Offset((q.Page - 1) * q.Size).Limit(q.Size).Scan(&tmp)

	rows := make([]types.DishVO, 0, len(tmp))
	for _, r := range tmp {
		rows = append(rows, types.DishVO{
			ID:            r.ID,
			WindowID:      r.WindowID,
			CategoryID:    r.CategoryID,
			Name:          r.Name,
			Price:         r.Price,
			OriginPrice:   r.OriginPrice,
			Status:        r.Status,
			Tags:          r.Tags,
			CafeteriaName: model.CafeteriaNames[r.CafeteriaID],
			WindowName:    r.WindowName,
			CategoryName:  r.CategoryName,
		})
	}
	return &types.PaginatedRows{Total: total, Rows: rows}, nil
}

func (s *CafeteriaService) CreateDish(d *model.Dish) error {
	return s.db.Create(d).Error
}

// BatchCreateDishes 批量导入菜品（同窗口）
func (s *CafeteriaService) BatchCreateDishes(req *types.BatchCreateDishRequest) (int, error) {
	dishes := make([]model.Dish, len(req.Dishes))
	for i, item := range req.Dishes {
		dishes[i] = model.Dish{
			WindowID:    req.WindowID,
			CategoryID:  item.CategoryID,
			Name:        item.Name,
			Price:       item.Price,
			OriginPrice: item.OriginPrice,
			Tags:        item.Tags,
			Status:      1,
		}
	}
	if err := s.db.CreateInBatches(dishes, 100).Error; err != nil {
		return 0, err
	}
	return len(dishes), nil
}

func (s *CafeteriaService) UpdateDish(id int, data map[string]interface{}) error {
	return s.db.Model(&model.Dish{}).Where("id = ?", id).Updates(data).Error
}

func (s *CafeteriaService) DeleteDish(id int) error {
	return s.db.Delete(&model.Dish{}, id).Error
}

// ---------- 同义词 CRUD ----------

func (s *CafeteriaService) ListSynonyms(page, size int, keyword string) (*types.PaginatedRows, error) {
	query := s.db.Model(&model.Synonym{})
	if keyword != "" {
		query = query.Where("word ILIKE ? OR synonym ILIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	var total int64
	query.Count(&total)

	var list []model.Synonym
	query.Order("id asc").Offset((page - 1) * size).Limit(size).Find(&list)

	return &types.PaginatedRows{Total: total, Rows: list}, nil
}

func (s *CafeteriaService) CreateSynonym(syn *model.Synonym) error {
	return s.db.Create(syn).Error
}

func (s *CafeteriaService) UpdateSynonym(id int, data map[string]interface{}) error {
	return s.db.Model(&model.Synonym{}).Where("id = ?", id).Updates(data).Error
}

func (s *CafeteriaService) DeleteSynonym(id int) error {
	return s.db.Delete(&model.Synonym{}, id).Error
}

// ---------- 比价 ----------

func (s *CafeteriaService) Compare(q *types.CompareQuery) (*types.CompareResponse, error) {
	query := s.db.Table("dishes").
		Select(`dishes.*, windows.name as window_name, windows.cafeteria_id,
			dish_categories.name as category_name`).
		Joins("LEFT JOIN windows ON windows.id = dishes.window_id").
		Joins("LEFT JOIN dish_categories ON dish_categories.id = dishes.category_id").
		Where("dishes.status = 1")

	if q.CampusID > 0 {
		query = query.Where("windows.campus_id = ?", q.CampusID)
	}
	if q.CafeteriaID > 0 {
		query = query.Where("windows.cafeteria_id = ?", q.CafeteriaID)
	}
	if q.CategoryID > 0 {
		query = query.Where("dishes.category_id = ?", q.CategoryID)
	}
	if q.Keyword != "" {
		var synonyms []string
		s.db.Model(&model.Synonym{}).
			Where("word ILIKE ? OR synonym ILIKE ?", "%"+q.Keyword+"%", "%"+q.Keyword+"%").
			Pluck("synonym", &synonyms)
		terms := append([]string{q.Keyword}, synonyms...)
		likeClause := ""
		args := make([]interface{}, 0)
		for i, t := range terms {
			if i > 0 {
				likeClause += " OR "
			}
			likeClause += "dishes.name ILIKE ?"
			args = append(args, "%"+t+"%")
		}
		query = query.Where("("+likeClause+")", args...)
	}

	// 临时结构
	type dishRow struct {
		model.Dish
		WindowName   string `json:"window_name"`
		CategoryName string `json:"category_name"`
		CafeteriaID  int    `json:"cafeteria_id"`
	}
	var tmp []dishRow
	order := "dishes.price asc"
	if q.Sort == "desc" {
		order = "dishes.price desc"
	}
	query.Order(order).Scan(&tmp)

	rows := make([]types.DishVO, 0, len(tmp))
	for _, r := range tmp {
		rows = append(rows, types.DishVO{
			ID:            r.ID,
			WindowID:      r.WindowID,
			CategoryID:    r.CategoryID,
			Name:          r.Name,
			Price:         r.Price,
			OriginPrice:   r.OriginPrice,
			Status:        r.Status,
			Tags:          r.Tags,
			CafeteriaName: model.CafeteriaNames[r.CafeteriaID],
			WindowName:    r.WindowName,
			CategoryName:  r.CategoryName,
		})
	}

	// 聚合统计
	var stats types.CompareStats
	stats.Count = len(rows)
	if stats.Count > 0 {
		var sum float64
		minPrice := math.MaxFloat64
		maxPrice := 0.0
		for _, r := range rows {
			sum += r.Price
			if r.Price < minPrice {
				minPrice = r.Price
			}
			if r.Price > maxPrice {
				maxPrice = r.Price
			}
		}
		stats.AvgPrice = math.Round(sum/float64(stats.Count)*100) / 100
		stats.MinPrice = minPrice
		stats.MaxPrice = maxPrice

		for i := range rows {
			if rows[i].Price == minPrice {
				rows[i].IsLowest = true
			}
		}
	}

	return &types.CompareResponse{Items: rows, Stats: stats}, nil
}
