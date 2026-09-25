package application

import (
	"github.com/domye/campus/pkg/dbutil"
	"context"
	"errors"
	"testing"
	"time"

	canteenDB "github.com/domye/campus/storage/database/canteen"
	commentDB "github.com/domye/campus/storage/database/comment"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/stretchr/testify/require"
)

// ---------- 评论 DB 仓库 stub ----------

// stubCommentDB 可配置的评论仓库替身。
type stubCommentDB struct {
	createErr       error
	comments        []commentDB.Comment
	listN           int64
	listErr         error
	deleteAffected  int64
	deleteErr       error
	approveAffected int64
	approveErr      error
	adminCountN     int64
	adminCountErr   error
	adminRows       []commentDB.AdminCommentRow
	adminErr        error
	randomRows      []commentDB.RandomCommentRow
	randomErr       error
	created         *commentDB.Comment
}

func (s *stubCommentDB) Create(_ context.Context, c *commentDB.Comment) error {
	s.created = c
	return s.createErr
}
func (s *stubCommentDB) ListByWindow(_ context.Context, _, _, _ int) (int64, []commentDB.Comment, error) {
	return s.listN, s.comments, s.listErr
}
func (s *stubCommentDB) Delete(_ context.Context, _, _ int) (int64, error) {
	return s.deleteAffected, s.deleteErr
}
func (s *stubCommentDB) DeleteByID(_ context.Context, _ int) (int64, error) {
	return s.deleteAffected, s.deleteErr
}
func (s *stubCommentDB) Approve(_ context.Context, _, _ int) (int64, error) {
	return s.approveAffected, s.approveErr
}
func (s *stubCommentDB) AdminCount(_ context.Context, _ string) (int64, error) {
	return s.adminCountN, s.adminCountErr
}
func (s *stubCommentDB) AdminList(_ context.Context, _ string, _, _ int) ([]commentDB.AdminCommentRow, error) {
	return s.adminRows, s.adminErr
}
func (s *stubCommentDB) Random(_ context.Context, _ int) ([]commentDB.RandomCommentRow, error) {
	return s.randomRows, s.randomErr
}
func (s *stubCommentDB) GetByID(_ context.Context, _ int) (*commentDB.Comment, error) {
	return nil, nil
}

var _ commentDB.RepoInterface = (*stubCommentDB)(nil)

// stubUserRepo 用户仓库替身，仅 GetUsersByIDs 参与评论业务。
type stubUserRepo struct {
	usersByIDs map[int]*userDB.User
	usersErr   error
}

func (s *stubUserRepo) GetUsersByIDs(_ context.Context, _ []int) (map[int]*userDB.User, error) {
	return s.usersByIDs, s.usersErr
}
func (s *stubUserRepo) CreateUser(context.Context, *userDB.User) error { return nil }
func (s *stubUserRepo) GetUserByUsername(context.Context, string) (*userDB.User, error) {
	return nil, nil
}
func (s *stubUserRepo) GetUserByID(context.Context, string) (*userDB.User, error) { return nil, nil }
func (s *stubUserRepo) GetUserByEmail(context.Context, string) (*userDB.User, error) {
	return nil, nil
}
func (s *stubUserRepo) GetUserByWeChatID(context.Context, string) (*userDB.User, error) {
	return nil, nil
}
func (s *stubUserRepo) UpdateLastLoginTime(context.Context, int, int64) error        { return nil }
func (s *stubUserRepo) UpdateUserWeChatID(context.Context, int, *string) error       { return nil }
func (s *stubUserRepo) UpdateUserProfile(context.Context, int, map[string]any) error { return nil }
func (s *stubUserRepo) UpdateUserPassword(context.Context, int, string) error        { return nil }
func (s *stubUserRepo) UpdateUserEmail(context.Context, int, *string) error          { return nil }

var _ userDB.UserRepoInterface = (*stubUserRepo)(nil)

// newCommentService 构造评论 Service，windowRepo 复用食堂 DB 替身。
func newCommentService(db *stubCommentDB, users *stubUserRepo, win *stubCanteenDB) *CommentService {
	return NewCommentService(db, users, win)
}

func TestCommentCreate_EmptyContent(t *testing.T) {
	svc := newCommentService(&stubCommentDB{}, &stubUserRepo{}, &stubCanteenDB{})

	_, err := svc.Create(context.Background(), 1, 1, "")
	require.ErrorIs(t, err, ErrContentEmpty)
}

func TestCommentCreate_WindowNotFound(t *testing.T) {
	svc := newCommentService(&stubCommentDB{}, &stubUserRepo{}, &stubCanteenDB{windowErr: dbutil.ErrNotFound})

	_, err := svc.Create(context.Background(), 99, 1, "好吃")
	require.EqualError(t, err, "窗口不存在")
}

func TestCommentCreate_WindowCheckError(t *testing.T) {
	svc := newCommentService(&stubCommentDB{}, &stubUserRepo{}, &stubCanteenDB{windowErr: errors.New("db down")})

	_, err := svc.Create(context.Background(), 1, 1, "好吃")
	require.EqualError(t, err, "db down")
}

func TestCommentCreate_Success(t *testing.T) {
	db := &stubCommentDB{}
	svc := newCommentService(db, &stubUserRepo{}, &stubCanteenDB{window: &canteenDB.Window{ID: 1}})

	got, err := svc.Create(context.Background(), 1, 7, "好吃")
	require.NoError(t, err)
	require.Equal(t, commentDB.CommentStatusPending, got.Status, "新评论应为待审核")
	require.Equal(t, 1, db.created.WindowID)
	require.Equal(t, 7, db.created.UserID)
}

func TestCommentCreate_DBError(t *testing.T) {
	db := &stubCommentDB{createErr: errors.New("db down")}
	svc := newCommentService(db, &stubUserRepo{}, &stubCanteenDB{window: &canteenDB.Window{ID: 1}})

	_, err := svc.Create(context.Background(), 1, 1, "好吃")
	require.EqualError(t, err, "db down")
}

func TestCommentListByWindow_Success(t *testing.T) {
	now := time.Now()
	db := &stubCommentDB{
		listN:    1,
		comments: []commentDB.Comment{{ID: 1, WindowID: 1, UserID: 7, Content: "赞", Status: 1, CreatedAt: now}},
	}
	users := &stubUserRepo{usersByIDs: map[int]*userDB.User{7: {Username: "alice"}}}
	svc := newCommentService(db, users, &stubCanteenDB{})

	total, list, err := svc.ListByWindow(context.Background(), 1, 1, 10, 7)
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, list, 1)
	require.Equal(t, "alice", list[0].Username)
	require.True(t, list[0].IsOwner, "当前用户即作者应标记 IsOwner")
}

func TestCommentListByWindow_UserRepoErrorPropagates(t *testing.T) {
	db := &stubCommentDB{
		listN:    1,
		comments: []commentDB.Comment{{ID: 1, UserID: 7, Content: "赞", Status: 1}},
	}
	svc := newCommentService(db, &stubUserRepo{usersErr: errors.New("db down")}, &stubCanteenDB{})

	_, _, err := svc.ListByWindow(context.Background(), 1, 1, 10, 9)
	require.EqualError(t, err, "db down", "用户名解析失败不得退化为匿名用户名")
}

// TestCommentListByWindow_DeletedUserIsAnonymous 用户名映射中缺失（已注销）才回落默认名。
func TestCommentListByWindow_DeletedUserIsAnonymous(t *testing.T) {
	db := &stubCommentDB{
		listN:    1,
		comments: []commentDB.Comment{{ID: 1, UserID: 7, Content: "赞", Status: 1}},
	}
	svc := newCommentService(db, &stubUserRepo{}, &stubCanteenDB{})

	_, list, err := svc.ListByWindow(context.Background(), 1, 1, 10, 9)
	require.NoError(t, err)
	require.Equal(t, defaultUsername, list[0].Username)
	require.False(t, list[0].IsOwner)
}

func TestCommentListByWindow_DBError(t *testing.T) {
	db := &stubCommentDB{listErr: errors.New("db down")}
	svc := newCommentService(db, &stubUserRepo{}, &stubCanteenDB{})

	_, _, err := svc.ListByWindow(context.Background(), 1, 1, 10, 1)
	require.EqualError(t, err, "db down")
}

func TestCommentDelete_Success(t *testing.T) {
	db := &stubCommentDB{deleteAffected: 1}
	svc := newCommentService(db, &stubUserRepo{}, &stubCanteenDB{})

	require.NoError(t, svc.Delete(context.Background(), 1, 7))
}

func TestCommentDelete_NotFound(t *testing.T) {
	db := &stubCommentDB{deleteAffected: 0}
	svc := newCommentService(db, &stubUserRepo{}, &stubCanteenDB{})

	require.ErrorIs(t, svc.Delete(context.Background(), 1, 7), ErrCommentNotFound)
}

func TestCommentDelete_DBError(t *testing.T) {
	db := &stubCommentDB{deleteErr: errors.New("db down")}
	svc := newCommentService(db, &stubUserRepo{}, &stubCanteenDB{})

	require.EqualError(t, svc.Delete(context.Background(), 1, 7), "db down")
}

func TestCommentAdminDelete_NotFound(t *testing.T) {
	svc := newCommentService(&stubCommentDB{}, &stubUserRepo{}, &stubCanteenDB{})

	require.ErrorIs(t, svc.AdminDelete(context.Background(), 1), ErrCommentNotFound)
}

func TestCommentAdminDelete_Success(t *testing.T) {
	db := &stubCommentDB{deleteAffected: 1}
	svc := newCommentService(db, &stubUserRepo{}, &stubCanteenDB{})

	require.NoError(t, svc.AdminDelete(context.Background(), 1))
}

func TestCommentAdminApprove_NotFound(t *testing.T) {
	svc := newCommentService(&stubCommentDB{}, &stubUserRepo{}, &stubCanteenDB{})

	require.ErrorIs(t, svc.AdminApprove(context.Background(), 1, 1), ErrCommentNotFound)
}

func TestCommentAdminApprove_Success(t *testing.T) {
	db := &stubCommentDB{approveAffected: 1}
	svc := newCommentService(db, &stubUserRepo{}, &stubCanteenDB{})

	require.NoError(t, svc.AdminApprove(context.Background(), 1, 1))
}

func TestCommentAdminList_Success(t *testing.T) {
	now := time.Now()
	db := &stubCommentDB{
		adminCountN: 1,
		adminRows: []commentDB.AdminCommentRow{{
			Comment:    commentDB.Comment{ID: 1, UserID: 7, Content: "c", Status: 1, CreatedAt: now},
			WindowName: "窗口A", CanteenID: 1, CampusID: 1,
		}},
	}
	users := &stubUserRepo{usersByIDs: map[int]*userDB.User{7: {Username: "alice"}}}
	svc := newCommentService(db, users, &stubCanteenDB{})

	total, rows, err := svc.AdminList(context.Background(), 1, 10, "1")
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, rows, 1)
	require.Equal(t, "alice", rows[0].Username)
	require.Equal(t, "一食堂", rows[0].CanteenName)
	require.Equal(t, "本部", rows[0].CampusName)
}

func TestCommentAdminList_CountError(t *testing.T) {
	db := &stubCommentDB{adminCountErr: errors.New("db down")}
	svc := newCommentService(db, &stubUserRepo{}, &stubCanteenDB{})

	_, _, err := svc.AdminList(context.Background(), 1, 10, "")
	require.EqualError(t, err, "db down")
}

func TestCommentRandom_DefaultLimit(t *testing.T) {
	// limit < 1 时应回退为 5 条，随机行仅 2 条则按实际返回。
	db := &stubCommentDB{randomRows: []commentDB.RandomCommentRow{
		{Comment: commentDB.Comment{ID: 1, UserID: 7, Content: "a"}, WindowName: "w1", CanteenID: 1, CampusID: 1},
		{Comment: commentDB.Comment{ID: 2, UserID: 8, Content: "b"}, WindowName: "w2", CanteenID: 2, CampusID: 2},
	}}
	users := &stubUserRepo{usersByIDs: map[int]*userDB.User{7: {Username: "alice"}}}
	svc := newCommentService(db, users, &stubCanteenDB{})

	rows, err := svc.Random(context.Background(), 0)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	require.Equal(t, "alice", rows[0].Username)
	require.Equal(t, defaultUsername, rows[1].Username, "缺失的用户名回退为匿名")
}

func TestCommentRandom_DBError(t *testing.T) {
	db := &stubCommentDB{randomErr: errors.New("db down")}
	svc := newCommentService(db, &stubUserRepo{}, &stubCanteenDB{})

	_, err := svc.Random(context.Background(), 5)
	require.EqualError(t, err, "db down")
}

func TestCollectIDs(t *testing.T) {
	got := collectIDs([]commentDB.Comment{{UserID: 3}, {UserID: 5}}, func(c commentDB.Comment) int { return c.UserID })
	require.Equal(t, []int{3, 5}, got)
}

func TestLookupUsername(t *testing.T) {
	m := map[int]string{1: "alice"}
	require.Equal(t, "alice", lookupUsername(m, 1))
	require.Equal(t, defaultUsername, lookupUsername(m, 2))
	require.Equal(t, defaultUsername, lookupUsername(nil, 1))
}
