package application

import (
	"context"
	"errors"
	"testing"

	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/dbutil"
	calendarDB "github.com/domye/campus/storage/database/calendar"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------- mock DB repo ----------

type mockDBRepo struct {
	calendarDB.RepoInterface

	listPublishedFn func(ctx context.Context) ([]calendarDB.CalendarEvent, error)
	adminListFn     func(ctx context.Context) ([]calendarDB.CalendarEvent, error)
	saveFn          func(ctx context.Context, row *calendarDB.CalendarEvent) error
	deleteFn        func(ctx context.Context, id int) error
}

func (m *mockDBRepo) ListPublished(ctx context.Context) ([]calendarDB.CalendarEvent, error) {
	return m.listPublishedFn(ctx)
}
func (m *mockDBRepo) AdminList(ctx context.Context) ([]calendarDB.CalendarEvent, error) {
	return m.adminListFn(ctx)
}
func (m *mockDBRepo) Save(ctx context.Context, row *calendarDB.CalendarEvent) error {
	return m.saveFn(ctx, row)
}
func (m *mockDBRepo) Delete(ctx context.Context, id int) error {
	return m.deleteFn(ctx, id)
}

func newSvc(repo *mockDBRepo) *Service {
	if repo == nil {
		repo = &mockDBRepo{}
	}
	return NewService(repo)
}

func TestListPublished(t *testing.T) {
	events := []calendarDB.CalendarEvent{
		{ID: 1, Title: "运动会", StartDate: "2025-10-21", EndDate: "2025-10-23", Status: "published"},
		{ID: 2, Title: "开学", StartDate: "2025-08-31", EndDate: "2025-08-31", Status: "published"},
	}
	svc := newSvc(&mockDBRepo{listPublishedFn: func(ctx context.Context) ([]calendarDB.CalendarEvent, error) {
		return events, nil
	}})

	vos, err := svc.ListPublished(context.Background())
	require.NoError(t, err)
	require.Len(t, vos, 2)
	// 保持仓储返回顺序，VO 不含状态之外的字段丢失
	assert.Equal(t, "运动会", vos[0].Title)
	assert.Equal(t, "2025-10-23", vos[0].EndDate)
	assert.Equal(t, "published", vos[0].Status)
}

func TestListPublished_RepoError(t *testing.T) {
	svc := newSvc(&mockDBRepo{listPublishedFn: func(ctx context.Context) ([]calendarDB.CalendarEvent, error) {
		return nil, errors.New("db down")
	}})
	_, err := svc.ListPublished(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "db down")
}

func TestSave_Valid(t *testing.T) {
	var saved *calendarDB.CalendarEvent
	svc := newSvc(&mockDBRepo{saveFn: func(ctx context.Context, row *calendarDB.CalendarEvent) error {
		saved = row
		return nil
	}})

	vo, err := svc.Save(context.Background(), &SaveEventRequest{
		Title: "  期末考试  ", StartDate: "2026-01-12", EndDate: "2026-01-16",
		Status: "published",
	})
	require.NoError(t, err)
	require.NotNil(t, saved)
	// 标题 trim、状态枚举规范化
	assert.Equal(t, "期末考试", saved.Title)
	assert.Equal(t, "published", saved.Status)
	assert.Equal(t, "期末考试", vo.Title)
}

func TestSave_UpdatePreservesID(t *testing.T) {
	var saved *calendarDB.CalendarEvent
	svc := newSvc(&mockDBRepo{saveFn: func(ctx context.Context, row *calendarDB.CalendarEvent) error {
		saved = row
		return nil
	}})

	_, err := svc.Save(context.Background(), &SaveEventRequest{
		ID: 7, Title: "改期", StartDate: "2025-11-01", EndDate: "2025-11-02",
	})
	require.NoError(t, err)
	assert.Equal(t, 7, saved.ID)
}

func TestSave_InvalidCases(t *testing.T) {
	cases := []struct {
		name string
		req  SaveEventRequest
	}{
		{"空标题", SaveEventRequest{Title: "  ", StartDate: "2025-09-01", EndDate: "2025-09-01"}},
		{"非法开始日期", SaveEventRequest{Title: "x", StartDate: "2025/09/01", EndDate: "2025-09-01"}},
		{"非法结束日期", SaveEventRequest{Title: "x", StartDate: "2025-09-01", EndDate: "09-01"}},
		{"结束早于开始", SaveEventRequest{Title: "x", StartDate: "2025-10-01", EndDate: "2025-09-30"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := newSvc(nil)
			_, err := svc.Save(context.Background(), &tc.req)
			require.Error(t, err)
		})
	}
}

func TestSave_InvalidStatusFallsBackToDraft(t *testing.T) {
	var saved *calendarDB.CalendarEvent
	svc := newSvc(&mockDBRepo{saveFn: func(ctx context.Context, row *calendarDB.CalendarEvent) error {
		saved = row
		return nil
	}})
	_, err := svc.Save(context.Background(), &SaveEventRequest{
		Title: "x", StartDate: "2025-09-01", EndDate: "2025-09-01", Status: "bogus",
	})
	require.NoError(t, err)
	assert.Equal(t, "draft", saved.Status)
}

func TestDelete(t *testing.T) {
	var deletedID int
	svc := newSvc(&mockDBRepo{deleteFn: func(ctx context.Context, id int) error {
		deletedID = id
		return nil
	}})
	require.NoError(t, svc.Delete(context.Background(), 3))
	assert.Equal(t, 3, deletedID)
}

func TestDelete_RepoError(t *testing.T) {
	svc := newSvc(&mockDBRepo{deleteFn: func(ctx context.Context, id int) error {
		return errors.New("db down")
	}})
	require.Error(t, svc.Delete(context.Background(), 1))
}

func TestDelete_NotFound(t *testing.T) {
	svc := newSvc(&mockDBRepo{deleteFn: func(ctx context.Context, id int) error {
		return dbutil.ErrNotFound
	}})
	err := svc.Delete(context.Background(), 1)
	require.Error(t, err)
	var appErr *apperror.AppError
	require.True(t, errors.As(err, &appErr), "应返回 AppError")
	assert.Equal(t, apperror.ErrCodeNotFound, appErr.Code)
}
