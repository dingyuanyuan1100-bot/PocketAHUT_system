package application

import (
	"context"
	"time"

	"github.com/domye/campus/pkg/logger"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	canteenCache "github.com/domye/campus/storage/redis/canteen"
)

// ---------- 分类 ----------

func (s *Service) ListCategories(ctx context.Context) ([]canteenDB.DishCategory, error) {
	var cached []canteenDB.DishCategory
	if err := s.cacheRepo.GetCategories(ctx, &cached); err == nil {
		return cached, nil
	}

	list, err := s.dbRepo.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.cacheRepo.SetCategories(ctx, list, time.Duration(s.ttlConfig.Categories)*time.Second); err != nil {
		logger.SysError("写入菜品分类缓存失败: " + err.Error())
	}
	return list, nil
}

func (s *Service) CreateCategory(ctx context.Context, req *CreateCategoryRequest) (*canteenDB.DishCategory, error) {
	cat := &canteenDB.DishCategory{
		Name:      req.Name,
		SortOrder: req.SortOrder,
	}
	if err := s.dbRepo.CreateCategory(ctx, cat); err != nil {
		return nil, err
	}
	s.invalidateCache(ctx, canteenCache.CacheKeyCategories)
	return cat, nil
}

func (s *Service) UpdateCategory(ctx context.Context, id int, data map[string]any) error {
	if err := s.dbRepo.UpdateCategory(ctx, id, data); err != nil {
		return err
	}
	s.invalidateCache(ctx, canteenCache.CacheKeyCategories)
	return nil
}

func (s *Service) DeleteCategory(ctx context.Context, id int) error {
	if err := s.dbRepo.DeleteCategory(ctx, id); err != nil {
		return err
	}
	s.invalidateCache(ctx, canteenCache.CacheKeyCategories)
	return nil
}
