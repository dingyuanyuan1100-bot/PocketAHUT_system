package application

import (
	"context"

	canteenDB "github.com/domye/campus/storage/database/canteen"
)

// ---------- 分类 ----------

func (s *Service) ListCategories() ([]canteenDB.DishCategory, error) {
	ctx := context.Background()
	var cached []canteenDB.DishCategory
	if err := s.cacheRepo.GetCategories(ctx, &cached); err == nil {
		return cached, nil
	}

	list, err := s.dbRepo.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	_ = s.cacheRepo.SetCategories(ctx, list, cacheTTLCategories)
	return list, nil
}

func (s *Service) CreateCategory(ctx context.Context, c *canteenDB.DishCategory) error {
	if err := s.dbRepo.CreateCategory(context.Background(), c); err != nil {
		return err
	}
	s.invalidateCache(ctx, "cache:canteen:categories")
	return nil
}

func (s *Service) UpdateCategory(ctx context.Context, id int, data map[string]any) error {
	if err := s.dbRepo.UpdateCategory(context.Background(), id, data); err != nil {
		return err
	}
	s.invalidateCache(ctx, "cache:canteen:categories")
	return nil
}

func (s *Service) DeleteCategory(ctx context.Context, id int) error {
	if err := s.dbRepo.DeleteCategory(context.Background(), id); err != nil {
		return err
	}
	s.invalidateCache(ctx, "cache:canteen:categories")
	return nil
}
