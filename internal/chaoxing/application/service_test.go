package application

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/shared/oplog"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/dbutil"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	"github.com/stretchr/testify/require"
)

// TestMain 初始化配置：解密/加密子系统密码依赖 config.GetConfig()，未初始化会失败。
func TestMain(m *testing.M) {
	config.SetForTesting(config.Config{
		Database: config.DatabaseConfig{SysPasswordEncryptKey: "test-chaoxing-key"},
	})
	m.Run()
}

// encryptPwd 用真实加密实现生成密文，保证 resolveChaoxingCreds 走真实解密路径。
func encryptPwd(t *testing.T, plain string) string {
	t.Helper()
	enc, err := credential.EncryptSysPassword(plain)
	require.NoError(t, err)
	return enc
}

// assertAppError 断言错误为指定错误码的 AppError。
func assertAppError(t *testing.T, err error, code apperror.ErrorCode) {
	t.Helper()
	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, code, appErr.Code)
}

// cookiesJSON 将 cookies 序列化为凭证缓存 token（与存储格式一致）。
func cookiesJSON(t *testing.T, cookies map[string]string) string {
	t.Helper()
	data, err := json.Marshal(cookies)
	require.NoError(t, err)
	return string(data)
}

// ---------- Stubs ----------

type stubChaoxingGateway struct {
	loginCookies   map[string]string
	loginErr       error
	loginCalls     int
	fetchCourses   []byte
	fetchCoursesFn func(cookies map[string]string) ([]byte, error)
	fetchMyWork    func(cookies map[string]string) ([]byte, error)
	fetchTask      func(cookies map[string]string, courseID, clazzID, cpi string) ([]byte, error)
}

func (g *stubChaoxingGateway) Login(context.Context, string, string) (map[string]string, error) {
	g.loginCalls++
	return g.loginCookies, g.loginErr
}

func (g *stubChaoxingGateway) FetchAllCourses(_ context.Context, cookies map[string]string) ([]byte, error) {
	if g.fetchCoursesFn != nil {
		return g.fetchCoursesFn(cookies)
	}
	return g.fetchCourses, nil
}

func (g *stubChaoxingGateway) FetchMyWork(_ context.Context, cookies map[string]string) ([]byte, error) {
	if g.fetchMyWork != nil {
		return g.fetchMyWork(cookies)
	}
	return nil, nil
}

func (g *stubChaoxingGateway) FetchCourseTasks(_ context.Context, cookies map[string]string, courseID, clazzID, cpi string) ([]byte, error) {
	if g.fetchTask != nil {
		return g.fetchTask(cookies, courseID, clazzID, cpi)
	}
	return nil, nil
}

var _ Gateway = (*stubChaoxingGateway)(nil)

type stubExtUserRepo struct {
	user      *extSysUserDB.SysUser
	userErr   error
	upserted  *extSysUserDB.SysUser
	upsertErr error
}

func (r *stubExtUserRepo) GetSysUserByUserID(context.Context, string, string) (*extSysUserDB.SysUser, error) {
	return r.user, r.userErr
}

func (r *stubExtUserRepo) DeleteSysUser(context.Context, string, string) error { return nil }
func (r *stubExtUserRepo) ListSysUsersByUserID(context.Context, string) ([]extSysUserDB.SysUser, error) {
	return nil, nil
}

func (r *stubExtUserRepo) UpsertSysUser(_ context.Context, userID, sysCode, username, password string) error {
	if r.upsertErr != nil {
		return r.upsertErr
	}
	r.upserted = &extSysUserDB.SysUser{UserID: userID, SysCode: sysCode, Username: username, Password: password}
	return nil
}

func (r *stubExtUserRepo) GetSysUserByUsername(context.Context, string, string) (*extSysUserDB.SysUser, error) {
	return nil, nil
}

func (r *stubExtUserRepo) UpdateVpnEnabled(context.Context, string, string, *bool) error { return nil }

var _ extSysUserDB.ExtUserRepoInterface = (*stubExtUserRepo)(nil)

type stubSysCredRepo struct {
	mu    sync.Mutex
	store map[string]*extSysUserCache.SysCredential
}

func newStubSysCredRepo() *stubSysCredRepo {
	return &stubSysCredRepo{store: make(map[string]*extSysUserCache.SysCredential)}
}

func (s *stubSysCredRepo) Get(_ context.Context, userID, sysCode string) (*extSysUserCache.SysCredential, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store[userID+"|"+sysCode], nil
}

func (s *stubSysCredRepo) All(context.Context, string) (extSysUserCache.SysCredentials, error) {
	return nil, nil
}

func (s *stubSysCredRepo) Set(_ context.Context, userID, sysCode, token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.store[userID+"|"+sysCode] = &extSysUserCache.SysCredential{Token: token}
	return nil
}

func (s *stubSysCredRepo) Delete(context.Context, string, string) error { return nil }

var _ extSysUserCache.SysCredentialRepoInterface = (*stubSysCredRepo)(nil)

// ---------- Helpers ----------

func newChaoxingService(gw Gateway, userRepo *stubExtUserRepo, credRepo *stubSysCredRepo) *Service {
	return NewService(gw, credRepo, credential.NewResolver(userRepo), oplog.NewRecorder())
}

func boundChaoxingUser(t *testing.T) *extSysUserDB.SysUser {
	t.Helper()
	return &extSysUserDB.SysUser{Username: "stu", Password: encryptPwd(t, "secret")}
}

// setupBoundUser 创建已绑定用户的测试环境
func setupBoundUser(t *testing.T) (*Service, *stubChaoxingGateway, *stubSysCredRepo) {
	t.Helper()
	credRepo := newStubSysCredRepo()
	credRepo.store["u1|chaoxing"] = &extSysUserCache.SysCredential{Token: cookiesJSON(t, map[string]string{"cx_cookie": "v1"})}
	userRepo := &stubExtUserRepo{user: boundChaoxingUser(t)}
	gw := &stubChaoxingGateway{}
	svc := newChaoxingService(gw, userRepo, credRepo)
	return svc, gw, credRepo
}

// ---------- Tests ----------

func TestBindChaoxing(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		credRepo := newStubSysCredRepo()
		userRepo := &stubExtUserRepo{}
		gw := &stubChaoxingGateway{loginCookies: map[string]string{"cx_cookie": "v1"}}
		svc := newChaoxingService(gw, userRepo, credRepo)

		err := svc.BindChaoxing(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"chaoxing": {Account: "stu", Password: "secret"}}), "u1", "stu", "secret")

		require.NoError(t, err)
		// 密码不再落库（凭证由前端设备持有）
		require.Nil(t, userRepo.upserted)
		cred, err := credRepo.Get(context.Background(), "u1", extSysUserCache.ChaoxingSysCode)
		require.NoError(t, err)
		require.Equal(t, cookiesJSON(t, map[string]string{"cx_cookie": "v1"}), cred.Token)
	})

	t.Run("login failure", func(t *testing.T) {
		gw := &stubChaoxingGateway{loginErr: errors.New("账号或密码错误")}
		svc := newChaoxingService(gw, &stubExtUserRepo{}, newStubSysCredRepo())

		err := svc.BindChaoxing(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"chaoxing": {Account: "stu", Password: "secret"}}), "u1", "stu", "secret")

		require.Error(t, err)
		require.Contains(t, err.Error(), "学习通登录验证失败")
	})

	t.Run("upsert failure ignored", func(t *testing.T) {
		// 密码不再落库，extRepo 错误不影响绑定
		userRepo := &stubExtUserRepo{upsertErr: errors.New("db down")}
		gw := &stubChaoxingGateway{loginCookies: map[string]string{"cx_cookie": "v1"}}
		svc := newChaoxingService(gw, userRepo, newStubSysCredRepo())

		err := svc.BindChaoxing(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"chaoxing": {Account: "stu", Password: "secret"}}), "u1", "stu", "secret")

		require.NoError(t, err)
	})
}

func TestGetCourses(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc, gw, _ := setupBoundUser(t)
		gw.fetchCourses = []byte(
			`<html><ul><li courseId="1001" clazzId="2001" personId="3001"><span class="course-name" title="高等数学">高等数学</span></li></ul></html>`,
		)

		resp, err := svc.GetCourses(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"chaoxing": {Account: "stu", Password: "secret"}}), "u1")

		require.NoError(t, err)
		require.True(t, resp.Success)
		require.Equal(t, 1, resp.Count)
		require.Equal(t, "高等数学", resp.Courses[0].Name)
		require.Equal(t, 0, gw.loginCalls)
	})

	t.Run("not bound", func(t *testing.T) {
		userRepo := &stubExtUserRepo{userErr: dbutil.ErrNotFound}
		svc := newChaoxingService(&stubChaoxingGateway{}, userRepo, newStubSysCredRepo())

		// 不注入凭证 → 无 context 无 DB → NOT_BOUND
		_, err := svc.GetCourses(context.Background(), "u1")

		assertAppError(t, err, apperror.ErrCodeNotBound)
	})

	t.Run("fetch error", func(t *testing.T) {
		svc, gw, _ := setupBoundUser(t)
		gw.fetchCoursesFn = func(map[string]string) ([]byte, error) {
			return nil, errors.New("upstream down")
		}

		_, err := svc.GetCourses(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"chaoxing": {Account: "stu", Password: "secret"}}), "u1")

		require.Error(t, err)
	})

	t.Run("session expired relogin", func(t *testing.T) {
		svc, gw, credRepo := setupBoundUser(t)
		expired := []byte(`<html>请重新<a href="https://passport2.chaoxing.com/login">登录</a></html>`)
		ok := []byte(`<html><ul><li courseId="1001" clazzId="2001" personId="3001"><span class="course-name" title="高数">高数</span></li></ul></html>`)
		gw.loginCookies = map[string]string{"cx_cookie": "fresh"}
		gw.fetchCoursesFn = func(map[string]string) ([]byte, error) {
			if gw.loginCalls == 0 {
				return expired, nil
			}
			return ok, nil
		}

		resp, err := svc.GetCourses(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"chaoxing": {Account: "stu", Password: "secret"}}), "u1")

		require.NoError(t, err)
		require.Len(t, resp.Courses, 1)
		require.Equal(t, 1, gw.loginCalls)
		cred, _ := credRepo.Get(context.Background(), "u1", extSysUserCache.ChaoxingSysCode)
		require.Equal(t, cookiesJSON(t, map[string]string{"cx_cookie": "fresh"}), cred.Token)
	})

	t.Run("session still expired after relogin", func(t *testing.T) {
		svc, gw, _ := setupBoundUser(t)
		expired := []byte(`<html>请重新<a href="https://passport2.chaoxing.com/login">登录</a></html>`)
		gw.loginCookies = map[string]string{"cx_cookie": "fresh"}
		gw.fetchCoursesFn = func(map[string]string) ([]byte, error) { return expired, nil }

		_, err := svc.GetCourses(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"chaoxing": {Account: "stu", Password: "secret"}}), "u1")

		assertAppError(t, err, apperror.ErrCodeUpstreamError)
		require.Equal(t, 1, gw.loginCalls)
	})
}

const myWorkHTML = `<html><body><ul>
	<li onclick="goTask(this);" data="d1">
		<a aria-label="作业名称第一章习题作业状态未提交所属课程高等数学">第一章习题</a>
		<p>第一章习题</p><span aria-hidden="true">未提交</span>
	</li>
	<li onclick="goTask(this);" data="d2">
		<a aria-label="作业名称第二章练习作业状态已提交所属课程高等数学">第二章练习</a>
		<p>第二章练习</p><span aria-hidden="true">已提交</span>
	</li>
	<li onclick="goTask(this);" data="d3">
		<a aria-label="作业名称听力作业作业状态未交所属课程大学英语">听力作业</a>
		<p>听力作业</p><span aria-hidden="true">未交</span>
	</li>
	<li onclick="goTask(this);" data="d4">
		<a aria-label="作业名称已截止作业作业状态未提交所属课程高等数学">已截止作业</a>
		<p>已截止作业</p><span aria-hidden="true">未提交</span>
		<img aria-hidden="true" src="//mooc1-api.chaoxing.com/mooc-ans/images/work/phone/task-work-gray.png">
	</li>
</ul></body></html>`

func TestGetWorks(t *testing.T) {
	t.Run("all works", func(t *testing.T) {
		svc, gw, _ := setupBoundUser(t)
		gw.fetchMyWork = func(map[string]string) ([]byte, error) {
			return []byte(myWorkHTML), nil
		}

		resp, err := svc.GetWorks(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"chaoxing": {Account: "stu", Password: "secret"}}), "u1")

		require.NoError(t, err)
		require.True(t, resp.Success)
		total := 0
		for _, cw := range resp.Result {
			total += len(cw.Works)
		}
		require.Equal(t, 4, total)
	})

	t.Run("unfinished only", func(t *testing.T) {
		svc, gw, _ := setupBoundUser(t)
		gw.fetchMyWork = func(map[string]string) ([]byte, error) {
			return []byte(myWorkHTML), nil
		}

		resp, err := svc.GetUnfinishedWorks(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"chaoxing": {Account: "stu", Password: "secret"}}), "u1")

		require.NoError(t, err)
		total := 0
		for _, cw := range resp.Result {
			total += len(cw.Works)
		}
		require.Equal(t, 2, total)
	})

	t.Run("unfinished exclude expired", func(t *testing.T) {
		svc, gw, _ := setupBoundUser(t)
		gw.fetchMyWork = func(map[string]string) ([]byte, error) {
			return []byte(myWorkHTML), nil
		}

		resp, err := svc.GetUnfinishedWorks(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"chaoxing": {Account: "stu", Password: "secret"}}), "u1")

		require.NoError(t, err)
		total := 0
		for _, cw := range resp.Result {
			total += len(cw.Works)
		}
		require.Equal(t, 2, total)
	})
}

func TestGetCourseWorks(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc, gw, _ := setupBoundUser(t)
		taskHTML := `<html><ul>
			<li onclick="goTask(this);" data1="53952991"><div role="text"><p>第六章 客观选择题</p><span>未交</span></div></li>
		</ul></html>`
		gw.fetchTask = func(_ map[string]string, courseID, clazzID, cpi string) ([]byte, error) {
			require.Equal(t, "c1", courseID)
			require.Equal(t, "cl1", clazzID)
			require.Equal(t, "cpi-1", cpi)
			return []byte(taskHTML), nil
		}

		detail, err := svc.GetCourseWorks(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"chaoxing": {Account: "stu", Password: "secret"}}), "u1", "c1", "cl1", "cpi-1")

		require.NoError(t, err)
		require.Equal(t, "c1", detail.CourseID)
		require.Len(t, detail.Works, 1)
		require.Equal(t, "53952991", detail.Works[0].TaskRefID)
	})

	t.Run("missing param", func(t *testing.T) {
		svc := newChaoxingService(&stubChaoxingGateway{}, &stubExtUserRepo{}, newStubSysCredRepo())

		_, err := svc.GetCourseWorks(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"chaoxing": {Account: "stu", Password: "secret"}}), "u1", "", "cl1", "cpi-1")

		assertAppError(t, err, apperror.ErrCodeBadRequest)
	})
}

// TestGetCoursesCachedCookiesDoNotOutliveBinding 回归：解绑后旧 cookies 缓存不能继续授权新请求。
func TestGetCoursesCachedCookiesDoNotOutliveBinding(t *testing.T) {
	userRepo := &stubExtUserRepo{userErr: dbutil.ErrNotFound}
	credRepo := newStubSysCredRepo()
	credRepo.store["u1|chaoxing"] = &extSysUserCache.SysCredential{Token: cookiesJSON(t, map[string]string{"cx_cookie": "v1"})}
	gw := &stubChaoxingGateway{fetchCoursesFn: func(map[string]string) ([]byte, error) {
		t.Fatal("绑定已删除时不应使用旧 cookies 请求上游")
		return nil, nil
	}}
	svc := newChaoxingService(gw, userRepo, credRepo)

	// 不注入凭证 → 绑定已删除，缓存不应被使用
	resp, err := svc.GetCourses(context.Background(), "u1")
	require.Nil(t, resp)
	assertAppError(t, err, apperror.ErrCodeNotBound)
}
