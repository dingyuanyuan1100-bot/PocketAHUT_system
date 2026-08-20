package application

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/domye/campus/pkg/apperror"
	calendarDB "github.com/domye/campus/storage/database/calendar"
	"gorm.io/gorm"
)

// dateLayout 校历日期格式（ISO，字典序=时间序）
const dateLayout = "2006-01-02"

// Service 校历业务逻辑层
type Service struct {
	dbRepo calendarDB.RepoInterface
}

func NewService(dbRepo calendarDB.RepoInterface) *Service {
	return &Service{dbRepo: dbRepo}
}

// ListPublished 返回已发布活动
func (s *Service) ListPublished(ctx context.Context) ([]CalendarVO, error) {
	rows, err := s.dbRepo.ListPublished(ctx)
	if err != nil {
		return nil, err
	}
	return toVOs(rows), nil
}

// AdminList 返回全部活动
func (s *Service) AdminList(ctx context.Context) ([]CalendarVO, error) {
	rows, err := s.dbRepo.AdminList(ctx)
	if err != nil {
		return nil, err
	}
	return toVOs(rows), nil
}

// Save 创建或更新活动
func (s *Service) Save(ctx context.Context, req *SaveEventRequest) (*CalendarVO, error) {
	if err := validate(req); err != nil {
		return nil, err
	}
	row := &calendarDB.CalendarEvent{
		Title:     strings.TrimSpace(req.Title),
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		Status:    normalizeStatus(req.Status),
	}
	if req.ID > 0 {
		row.ID = req.ID
	}
	if err := s.dbRepo.Save(ctx, row); err != nil {
		return nil, err
	}
	vo := toVO(*row)
	return &vo, nil
}

// Delete 删除活动；记录不存在时返回 ErrCodeNotFound
func (s *Service) Delete(ctx context.Context, id int) error {
	err := s.dbRepo.Delete(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperror.NewAppError(apperror.ErrCodeNotFound, "校历活动不存在")
	}
	return err
}

// validate 校验保存请求
func validate(req *SaveEventRequest) error {
	if strings.TrimSpace(req.Title) == "" {
		return apperror.NewAppError(apperror.ErrCodeInvalidParam, "标题不能为空")
	}
	if !validDate(req.StartDate) || !validDate(req.EndDate) {
		return apperror.NewAppError(apperror.ErrCodeInvalidParam, "日期格式必须为 YYYY-MM-DD")
	}
	if req.EndDate < req.StartDate {
		return apperror.NewAppError(apperror.ErrCodeInvalidParam, "结束日期不能早于开始日期")
	}
	return nil
}

// validDate 校验日期字符串是否为合法 YYYY-MM-DD
func validDate(v string) bool {
	_, err := time.Parse(dateLayout, v)
	return err == nil
}

// normalizeStatus 状态规范化：非 published 一律视为 draft
func normalizeStatus(status string) string {
	if status == calendarDB.StatusPublished {
		return status
	}
	return calendarDB.StatusDraft
}

// toVOs 批量转换模型为视图
func toVOs(rows []calendarDB.CalendarEvent) []CalendarVO {
	vos := make([]CalendarVO, len(rows))
	for i, r := range rows {
		vos[i] = toVO(r)
	}
	return vos
}

// toVO 将模型转换为视图
func toVO(e calendarDB.CalendarEvent) CalendarVO {
	return CalendarVO{
		ID: e.ID, Title: e.Title, StartDate: e.StartDate,
		EndDate: e.EndDate, Status: e.Status,
	}
}
