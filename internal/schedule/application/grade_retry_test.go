package application

import (
	"context"
	"errors"
	"testing"

	"github.com/domye/campus/internal/client"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/stretchr/testify/require"
)

type stubGradeService struct {
	grades []jwxtApp.JwxtGradeResponse
	err    error
}

func (s *stubGradeService) GetJwxtGradesWithPlan(context.Context, string, jwxtApp.JwxtGradeQueryRequest) ([]jwxtApp.JwxtGradeResponse, error) {
	return s.grades, s.err
}

type stubScheduleCache struct {
	value    string
	setCalls int
}

func (c *stubScheduleCache) Get(context.Context, string) (string, error) { return c.value, nil }
func (c *stubScheduleCache) Set(_ context.Context, _ string, value string, _ int64) error {
	c.setCalls++
	c.value = value
	return nil
}
func (c *stubScheduleCache) IsNil(error) bool { return false }

type stubMailGateway struct {
	err   error
	calls int
}

func (g *stubMailGateway) Send(context.Context, client.MailMessage) error {
	g.calls++
	return g.err
}
func (g *stubMailGateway) Close(context.Context) error { return nil }

func TestExecuteGradeRetriesNotificationAfterMailFailure(t *testing.T) {
	oldGrades := []jwxtApp.JwxtGradeResponse{{CourseName: "高等数学", Score: "88", Credit: "5"}}
	newGrades := []jwxtApp.JwxtGradeResponse{{CourseName: "高等数学", Score: "95", Credit: "5"}}
	cache := &stubScheduleCache{value: gradeHash(oldGrades)}
	mailErr := errors.New("smtp unavailable")
	mail := &stubMailGateway{err: mailErr}
	email := "student@example.com"
	s := NewScheduler(SchedulerConfig{}, SchedulerDeps{
		MailGW:    mail,
		CacheRepo: cache,
		UserRepo:  &fakeUserRepo{users: map[string]*userDB.User{"7": {Username: "student", Email: &email}}},
	})
	s.jwxtService = &stubGradeService{grades: newGrades}

	err := s.executeGrade(context.Background(), userDB.UserTaskSchedule{UserID: 7})
	require.ErrorIs(t, err, mailErr)
	require.Equal(t, 1, mail.calls)

	mail.err = nil
	err = s.executeGrade(context.Background(), userDB.UserTaskSchedule{UserID: 7})
	require.NoError(t, err)
	require.Equal(t, 2, mail.calls, "a failed delivery must remain pending for the next scheduler retry")
	require.Equal(t, gradeHash(newGrades), cache.value)
}
