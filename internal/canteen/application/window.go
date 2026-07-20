package application

import (
	"context"

	canteenDB "github.com/domye/campus/storage/database/canteen"
	"github.com/domye/campus/pkg/apperror"
)

// ---------- 窗口 ----------

func (s *Service) ListWindows(q *WindowQuery) (*apperror.PaginatedRows, error) {
	ctx := context.Background()
	paramsHash := s.cacheRepo.WindowsKey(q)
	var cached apperror.PaginatedRows
	if err := s.cacheRepo.GetWindows(ctx, paramsHash, &cached); err == nil {
		return &cached, nil
	}

	total, list, err := s.dbRepo.ListWindows(ctx, q.CampusID, q.CanteenID, q.Keyword, q.Page, q.Size)
	if err != nil {
		return nil, err
	}
	result := &apperror.PaginatedRows{Total: total, Rows: list}
	_ = s.cacheRepo.SetWindows(ctx, paramsHash, result, cacheTTLWindows)
	return result, nil
}

func (s *Service) CreateWindow(ctx context.Context, w *canteenDB.Window) error {
	if err := s.dbRepo.CreateWindow(context.Background(), w); err != nil {
		return err
	}
	s.invalidateCache(ctx, "cache:canteen:windows")
	return nil
}

func (s *Service) UpdateWindow(ctx context.Context, id int, data map[string]any) error {
	if err := s.dbRepo.UpdateWindow(context.Background(), id, data); err != nil {
		return err
	}
	s.invalidateCache(ctx, "cache:canteen:windows")
	return nil
}

func (s *Service) DeleteWindow(ctx context.Context, id int) error {
	if err := s.dbRepo.DeleteWindow(context.Background(), id); err != nil {
		return err
	}
	s.invalidateCache(ctx, "cache:canteen:windows")
	return nil
}
