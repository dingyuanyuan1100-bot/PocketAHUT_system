package application

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"

	"github.com/domye/campus/config"
	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
	"github.com/domye/campus/pkg/apperror"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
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
	enc, err := infrastructure.EncryptSysPassword(plain)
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

// stubChaoxingGateway 学习通网关替身，各方法可配置并记录登录次数。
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

// stubExtUserRepo 外部系统用户仓库替身，记录 Upsert 结果。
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

// stubSysCredRepo 有状态凭证仓库替身（key: userID|sysCode，token 为 JSON cookies）。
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

func (s *stubSysCredRepo) GetElectricityCredential(context.Context) (map[string]string, error) {
	return nil, nil
}

func (s *stubSysCredRepo) SetElectricityCredential(context.Context, map[string]string) error {
	return nil
}

var _ extSysUserCache.SysCredentialRepoInterface = (*stubSysCredRepo)(nil)

// newChaoxingService 构造学习通服务（使用真实 NewService 覆盖构造路径）。
func newChaoxingService(gw Gateway, userRepo *stubExtUserRepo, credRepo *stubSysCredRepo) *Service {
	return NewService(gw, credRepo, userRepo)
}

// boundChaoxingUser 构造已绑定用户（含加密密码）。
func boundChaoxingUser(t *testing.T) *extSysUserDB.SysUser {
	t.Helper()
	return &extSysUserDB.SysUser{Username: "stu", Password: encryptPwd(t, "secret")}
}

// ---------- BindChaoxing ----------

func TestBindChaoxingSuccess(t *testing.T) {
	credRepo := newStubSysCredRepo()
	userRepo := &stubExtUserRepo{}
	gw := &stubChaoxingGateway{loginCookies: map[string]string{"cx_cookie": "v1"}}
	svc := newChaoxingService(gw, userRepo, credRepo)

	err := svc.BindChaoxing(context.Background(), "u1", "stu", "secret")

	require.NoError(t, err)
	require.NotNil(t, userRepo.upserted)
	require.Equal(t, "stu", userRepo.upserted.Username)
	// 保存的密码应为密文，可解密还原。
	plain, derr := infrastructure.DecryptSysCredPassword(userRepo.upserted.Password)
	require.Nil(t, derr)
	require.Equal(t, "secret", plain)
	// 凭证应写入缓存（key 为用户名）。
	cred, err := credRepo.Get(context.Background(), "stu", extSysUserCache.ChaoxingSysCode)
	require.NoError(t, err)
	require.NotNil(t, cred)
	require.Equal(t, cookiesJSON(t, map[string]string{"cx_cookie": "v1"}), cred.Token)
}

func TestBindChaoxingLoginFailure(t *testing.T) {
	gw := &stubChaoxingGateway{loginErr: errors.New("账号或密码错误")}
	svc := newChaoxingService(gw, &stubExtUserRepo{}, newStubSysCredRepo())

	err := svc.BindChaoxing(context.Background(), "u1", "stu", "secret")

	require.Error(t, err)
	require.Contains(t, err.Error(), "学习通登录验证失败")
}

func TestBindChaoxingUpsertFailure(t *testing.T) {
	userRepo := &stubExtUserRepo{upsertErr: errors.New("db down")}
	gw := &stubChaoxingGateway{loginCookies: map[string]string{"cx_cookie": "v1"}}
	svc := newChaoxingService(gw, userRepo, newStubSysCredRepo())

	err := svc.BindChaoxing(context.Background(), "u1", "stu", "secret")

	require.Error(t, err)
}

// ---------- GetCourses ----------

func TestGetCoursesSuccess(t *testing.T) {
	credRepo := newStubSysCredRepo()
	credRepo.store["stu|chaoxing"] = &extSysUserCache.SysCredential{Token: cookiesJSON(t, map[string]string{"cx_cookie": "v1"})}
	userRepo := &stubExtUserRepo{user: boundChaoxingUser(t)}
	gw := &stubChaoxingGateway{fetchCourses: []byte(
		`<html><ul><li courseId="1001" clazzId="2001" personId="3001"><span class="course-name" title="高等数学">高等数学</span></li></ul></html>`,
	)}
	svc := newChaoxingService(gw, userRepo, credRepo)

	resp, err := svc.GetCourses(context.Background(), "u1")

	require.NoError(t, err)
	require.True(t, resp.Success)
	require.Equal(t, 1, resp.Count)
	require.Equal(t, "高等数学", resp.Courses[0].Name)
	require.Equal(t, "1001", resp.Courses[0].CourseID)
	require.Equal(t, 0, gw.loginCalls) // 命中凭证缓存，不触发登录
}

func TestGetCoursesNotBound(t *testing.T) {
	userRepo := &stubExtUserRepo{userErr: errors.New("not found")}
	svc := newChaoxingService(&stubChaoxingGateway{}, userRepo, newStubSysCredRepo())

	_, err := svc.GetCourses(context.Background(), "u1")

	assertAppError(t, err, apperror.ErrCodeNotBound)
}

func TestGetCoursesFetchError(t *testing.T) {
	credRepo := newStubSysCredRepo()
	credRepo.store["stu|chaoxing"] = &extSysUserCache.SysCredential{Token: cookiesJSON(t, map[string]string{"cx_cookie": "v1"})}
	userRepo := &stubExtUserRepo{user: boundChaoxingUser(t)}
	gw := &stubChaoxingGateway{fetchCoursesFn: func(map[string]string) ([]byte, error) {
		return nil, errors.New("upstream down")
	}}
	svc := newChaoxingService(gw, userRepo, credRepo)

	_, err := svc.GetCourses(context.Background(), "u1")

	require.Error(t, err)
}

// TestGetCoursesSessionExpiredRelogin 会话过期时清除缓存强制重登后重试一次。
func TestGetCoursesSessionExpiredRelogin(t *testing.T) {
	credRepo := newStubSysCredRepo()
	credRepo.store["stu|chaoxing"] = &extSysUserCache.SysCredential{Token: cookiesJSON(t, map[string]string{"cx_cookie": "old"})}
	userRepo := &stubExtUserRepo{user: boundChaoxingUser(t)}
	expired := []byte(`<html>请重新<a href="https://passport2.chaoxing.com/login">登录</a></html>`)
	ok := []byte(`<html><ul><li courseId="1001" clazzId="2001" personId="3001"><span class="course-name" title="高数">高数</span></li></ul></html>`)
	var gw *stubChaoxingGateway
	gw = &stubChaoxingGateway{
		loginCookies: map[string]string{"cx_cookie": "fresh"},
		fetchCoursesFn: func(map[string]string) ([]byte, error) {
			if gw.loginCalls == 0 {
				return expired, nil
			}
			return ok, nil
		},
	}
	svc := newChaoxingService(gw, userRepo, credRepo)

	resp, err := svc.GetCourses(context.Background(), "u1")

	require.NoError(t, err)
	require.Len(t, resp.Courses, 1)
	require.Equal(t, 1, gw.loginCalls) // 强制重登一次
	// 重登后的新凭证应回写缓存。
	cred, _ := credRepo.Get(context.Background(), "stu", extSysUserCache.ChaoxingSysCode)
	require.Equal(t, cookiesJSON(t, map[string]string{"cx_cookie": "fresh"}), cred.Token)
}

// TestGetCoursesSessionExpiredStillExpired 重登后仍过期 → 上抛凭证过期错误。
func TestGetCoursesSessionExpiredStillExpired(t *testing.T) {
	credRepo := newStubSysCredRepo()
	credRepo.store["stu|chaoxing"] = &extSysUserCache.SysCredential{Token: cookiesJSON(t, map[string]string{"cx_cookie": "old"})}
	userRepo := &stubExtUserRepo{user: boundChaoxingUser(t)}
	expired := []byte(`<html>请重新<a href="https://passport2.chaoxing.com/login">登录</a></html>`)
	gw := &stubChaoxingGateway{
		loginCookies:    map[string]string{"cx_cookie": "fresh"},
		fetchCoursesFn:  func(map[string]string) ([]byte, error) { return expired, nil },
	}
	svc := newChaoxingService(gw, userRepo, credRepo)

	_, err := svc.GetCourses(context.Background(), "u1")

	assertAppError(t, err, apperror.ErrCodeUpstreamError)
	require.Equal(t, 1, gw.loginCalls)
}

// ---------- GetWorks / GetUnfinishedWorks ----------

// myWorkHTML 作业列表页面样例（两条未交 + 一条已提交）。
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
</ul></body></html>`

func TestGetWorksSuccess(t *testing.T) {
	credRepo := newStubSysCredRepo()
	credRepo.store["stu|chaoxing"] = &extSysUserCache.SysCredential{Token: cookiesJSON(t, map[string]string{"cx_cookie": "v1"})}
	userRepo := &stubExtUserRepo{user: boundChaoxingUser(t)}
	gw := &stubChaoxingGateway{fetchMyWork: func(map[string]string) ([]byte, error) {
		return []byte(myWorkHTML), nil
	}}
	svc := newChaoxingService(gw, userRepo, credRepo)

	resp, err := svc.GetWorks(context.Background(), "u1")

	require.NoError(t, err)
	require.True(t, resp.Success)
	// 不过滤：2 门课共 3 条作业。
	total := 0
	for _, cw := range resp.Result {
		total += len(cw.Works)
	}
	require.Equal(t, 3, total)
}

// TestGetUnfinishedWorksSuccess 未完成作业仅保留未提交/未交。
func TestGetUnfinishedWorksSuccess(t *testing.T) {
	credRepo := newStubSysCredRepo()
	credRepo.store["stu|chaoxing"] = &extSysUserCache.SysCredential{Token: cookiesJSON(t, map[string]string{"cx_cookie": "v1"})}
	userRepo := &stubExtUserRepo{user: boundChaoxingUser(t)}
	gw := &stubChaoxingGateway{fetchMyWork: func(map[string]string) ([]byte, error) {
		return []byte(myWorkHTML), nil
	}}
	svc := newChaoxingService(gw, userRepo, credRepo)

	resp, err := svc.GetUnfinishedWorks(context.Background(), "u1")

	require.NoError(t, err)
	require.True(t, resp.Success)
	total := 0
	for _, cw := range resp.Result {
		total += len(cw.Works)
	}
	require.Equal(t, 2, total)
}

// ---------- GetCourseWorks ----------

func TestGetCourseWorksSuccess(t *testing.T) {
	credRepo := newStubSysCredRepo()
	credRepo.store["stu|chaoxing"] = &extSysUserCache.SysCredential{Token: cookiesJSON(t, map[string]string{"cx_cookie": "v1"})}
	userRepo := &stubExtUserRepo{user: boundChaoxingUser(t)}
	taskHTML := `<html><ul>
		<li onclick="goTask(this);" data1="53952991"><div role="text"><p>第六章 客观选择题</p><span>未交</span></div></li>
	</ul></html>`
	gw := &stubChaoxingGateway{fetchTask: func(_ map[string]string, courseID, clazzID, cpi string) ([]byte, error) {
		require.Equal(t, "c1", courseID)
		require.Equal(t, "cl1", clazzID)
		require.Equal(t, "cpi-1", cpi)
		return []byte(taskHTML), nil
	}}
	svc := newChaoxingService(gw, userRepo, credRepo)

	detail, err := svc.GetCourseWorks(context.Background(), "u1", "c1", "cl1", "cpi-1")

	require.NoError(t, err)
	require.Equal(t, "c1", detail.CourseID)
	require.Len(t, detail.Works, 1)
	require.Equal(t, "53952991", detail.Works[0].TaskRefID)
}

func TestGetCourseWorksMissingParam(t *testing.T) {
	svc := newChaoxingService(&stubChaoxingGateway{}, &stubExtUserRepo{}, newStubSysCredRepo())

	_, err := svc.GetCourseWorks(context.Background(), "u1", "", "cl1", "cpi-1")

	assertAppError(t, err, apperror.ErrCodeBadRequest)
}

// ---------- clientIsSessionExpired ----------

func TestClientIsSessionExpired(t *testing.T) {
	require.True(t, clientIsSessionExpired([]byte(`<html>用户登录</html>`)))
	require.True(t, clientIsSessionExpired([]byte(`<html>请重新<a href="https://passport2.chaoxing.com/login">登录</a></html>`)))
	require.False(t, clientIsSessionExpired([]byte(`<html>正常页面</html>`)))
	require.False(t, clientIsSessionExpired(nil))
}
