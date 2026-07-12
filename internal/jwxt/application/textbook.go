package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/domye/campus/internal/jwxt/infrastructure/parser"
	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
)

// ---------- 教材查询 ----------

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
		return nil, fmt.Errorf("查询教材失败: %w", err)
	}

	items := parser.ParseJwxtTextbooks(string(body))
	if items == nil {
		return nil, errors.New("解析教材数据失败")
	}

	_ = s.jwxtCacheRepo.SetTextbook(ctx, userID, params.Xnxqid, items, 6*time.Hour+infrastructure.AddRandomTimeShift(-1*time.Hour, 1*time.Hour))
	return items, nil
}
