package campusmap

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
)

type PlaceFilter struct {
	CampusID, CategoryID int
	Keyword, Status      string
	Page, Size           int
	MinLat, MaxLat       float64
	MinLng, MaxLng       float64
}

type Repo struct{ db *gorm.DB }

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) ListCampuses(ctx context.Context, publishedOnly bool) ([]Campus, error) {
	var rows []Campus
	q := r.db.WithContext(ctx).Order("sort_order asc, id asc")
	if publishedOnly {
		q = q.Where("status = ?", StatusPublished)
	}
	return rows, q.Find(&rows).Error
}

func (r *Repo) GetCampus(ctx context.Context, id int, publishedOnly bool) (*Campus, error) {
	var row Campus
	q := r.db.WithContext(ctx).Where("id = ?", id)
	if publishedOnly {
		q = q.Where("status = ?", StatusPublished)
	}
	if err := q.First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repo) SaveCampus(ctx context.Context, row *Campus) error {
	return r.db.WithContext(ctx).Save(row).Error
}
func (r *Repo) DeleteCampus(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&Campus{}, id).Error
}

func (r *Repo) ListCategories(ctx context.Context, publishedOnly bool) ([]Category, error) {
	var rows []Category
	q := r.db.WithContext(ctx).Order("sort_order asc, id asc")
	if publishedOnly {
		q = q.Where("status = ?", StatusPublished)
	}
	return rows, q.Find(&rows).Error
}

func (r *Repo) GetCategory(ctx context.Context, id int) (*Category, error) {
	var row Category
	if err := r.db.WithContext(ctx).First(&row, id).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repo) SaveCategory(ctx context.Context, row *Category) error {
	return r.db.WithContext(ctx).Save(row).Error
}
func (r *Repo) DeleteCategory(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&Category{}, id).Error
}

func (r *Repo) placeQuery(ctx context.Context, f PlaceFilter) *gorm.DB {
	q := r.db.WithContext(ctx).Model(&Place{})
	if f.CampusID > 0 {
		q = q.Where("campus_id = ?", f.CampusID)
	}
	if f.CategoryID > 0 {
		q = q.Where("category_id = ?", f.CategoryID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if keyword := strings.TrimSpace(f.Keyword); keyword != "" {
		pattern := "%" + strings.ToLower(keyword) + "%"
		q = q.Where("LOWER(name) LIKE ? OR LOWER(CAST(aliases AS TEXT)) LIKE ? OR LOWER(description) LIKE ?", pattern, pattern, pattern)
	}
	if f.MinLat != 0 || f.MaxLat != 0 || f.MinLng != 0 || f.MaxLng != 0 {
		q = q.Where("latitude BETWEEN ? AND ? AND longitude BETWEEN ? AND ?", f.MinLat, f.MaxLat, f.MinLng, f.MaxLng)
	}
	return q
}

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
	q := r.placeQuery(ctx, f)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	var rows []Place
	err := q.Preload("Category").Preload("Entrances", func(tx *gorm.DB) *gorm.DB { return tx.Order("sort_order asc, id asc") }).
		Preload("Images", func(tx *gorm.DB) *gorm.DB { return tx.Order("sort_order asc, id asc") }).
		Order("sort_order asc, id asc").Offset((f.Page - 1) * f.Size).Limit(f.Size).Find(&rows).Error
	return total, rows, err
}

func (r *Repo) GetPlace(ctx context.Context, id int, publishedOnly bool) (*Place, error) {
	var row Place
	q := r.db.WithContext(ctx).Preload("Campus").Preload("Category").
		Preload("Entrances", func(tx *gorm.DB) *gorm.DB { return tx.Order("sort_order asc, id asc") }).
		Preload("Images", func(tx *gorm.DB) *gorm.DB { return tx.Order("sort_order asc, id asc") }).Where("id = ?", id)
	if publishedOnly {
		q = q.Where("status = ?", StatusPublished)
	}
	if err := q.First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repo) SavePlace(ctx context.Context, row *Place) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		entrances, images := row.Entrances, row.Images
		row.Entrances, row.Images = nil, nil
		if err := tx.Save(row).Error; err != nil {
			return err
		}
		if err := tx.Where("place_id = ?", row.ID).Delete(&Entrance{}).Error; err != nil {
			return err
		}
		if err := tx.Where("place_id = ?", row.ID).Delete(&PlaceImage{}).Error; err != nil {
			return err
		}
		for i := range entrances {
			entrances[i].ID = 0
			entrances[i].PlaceID = row.ID
		}
		for i := range images {
			images[i].ID = 0
			images[i].PlaceID = row.ID
		}
		if len(entrances) > 0 {
			if err := tx.Create(&entrances).Error; err != nil {
				return err
			}
		}
		if len(images) > 0 {
			if err := tx.Create(&images).Error; err != nil {
				return err
			}
		}
		row.Entrances, row.Images = entrances, images
		return nil
	})
}

func (r *Repo) BatchCreatePlaces(ctx context.Context, rows []Place) error {
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(rows, 100).Error
}

func (r *Repo) DeletePlace(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&Place{}, id).Error
}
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

func (r *Repo) Trending(ctx context.Context, campusID, limit int) ([]Place, error) {
	if limit < 1 || limit > 20 {
		limit = 8
	}
	var rows []Place
	q := r.db.WithContext(ctx).Where("status = ?", StatusPublished)
	if campusID > 0 {
		q = q.Where("campus_id = ?", campusID)
	}
	err := q.Preload("Category").Preload("Images", func(tx *gorm.DB) *gorm.DB { return tx.Order("sort_order asc, id asc").Limit(1) }).
		Order("view_count desc, sort_order asc, id asc").Limit(limit).Find(&rows).Error
	return rows, err
}


func IsNotFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }
