package application

import (
	"context"
	"time"

	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/strutil"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	canteenCache "github.com/domye/campus/storage/redis/canteen"
)

// ---------- 窗口 ----------

func (s *Service) ListWindows(ctx context.Context, q *WindowQuery) (*httputil.PaginatedRows, error) {
	paramsHash := s.cacheRepo.ParamsHash(q)
	var cached httputil.PaginatedRows
	if err := s.cacheRepo.GetWindows(ctx, paramsHash, &cached); err == nil {
		return &cached, nil
	}

	total, list, err := s.dbRepo.ListWindows(ctx, q.CampusID, q.CanteenID, q.Keyword, q.Page, q.Size)
	if err != nil {
		return nil, err
	}
	result := &httputil.PaginatedRows{Total: total, Rows: list}
	if err := s.cacheRepo.SetWindows(ctx, paramsHash, result, time.Duration(s.ttlConfig.Windows)*time.Second); err != nil {
		logger.SysError("写入窗口列表缓存失败: " + err.Error())
	}
	return result, nil
}

func (s *Service) CreateWindow(ctx context.Context, req *CreateWindowRequest) (*canteenDB.Window, error) {
	win := &canteenDB.Window{
		CanteenID: req.CanteenID,
		CampusID:  req.CampusID,
		Name:      req.Name,
		Desc:      strutil.StringPtr(req.Desc),
		Status:    req.Status,
	}
	if err := s.dbRepo.CreateWindow(ctx, win); err != nil {
		return nil, err
	}
	s.invalidateCache(ctx, canteenCache.CacheKeyWindows)
	return win, nil
}

func (s *Service) UpdateWindow(ctx context.Context, id int, data map[string]any) error {
	if err := s.dbRepo.UpdateWindow(ctx, id, data); err != nil {
		return err
	}
	s.invalidateCache(ctx, canteenCache.CacheKeyWindows)
	return nil
}

func (s *Service) DeleteWindow(ctx context.Context, id int) error {
	if err := s.dbRepo.DeleteWindow(ctx, id); err != nil {
		return err
	}
	s.invalidateCache(ctx, canteenCache.CacheKeyWindows)
	return nil
}
