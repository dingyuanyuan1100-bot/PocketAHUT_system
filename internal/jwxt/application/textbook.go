package application

import (
	"context"
	"time"

	"github.com/domye/campus/internal/jwxt/infrastructure/parser"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/timeutil"
)

// GetJwxtTextbooks 查询教材（缓存 6 小时 + 随机偏移）
func (s *Service) GetJwxtTextbooks(ctx context.Context, userID string, params JwxtTextbookRequest) ([]JwxtTextbookItem, error) {
	var cached []JwxtTextbookItem
	if err := s.jwxtCacheRepo.GetTextbook(ctx, userID, params.Xnxqid, &cached); err == nil && cached != nil {
		return cached, nil
	}

	body, err := s.JwxtRequest(ctx, userID, "POST", "/nxsjc/xsjcqr", map[string]string{
		"xnxqid": params.Xnxqid,
	})
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询教材失败", err)
	}

	items, err := parser.ParseJwxtTextbooksBytes(body)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "解析教材数据失败", err)
	}
	if items == nil {
		return nil, apperror.NewAppError(apperror.ErrCodeInternal, "教材数据为空")
	}

	if err := s.jwxtCacheRepo.SetTextbook(ctx, userID, params.Xnxqid, items, 6*time.Hour+timeutil.AddRandomTimeShift(-1*time.Hour, 1*time.Hour)); err != nil {
		logger.SysError("写入教材缓存失败: " + err.Error())
	}
	return items, nil
}
