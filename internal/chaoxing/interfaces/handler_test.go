package interfaces

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/chaoxing/application"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/shared/oplog"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/dbutil"
	"github.com/domye/campus/pkg/jwt"
	"github.com/domye/campus/pkg/response"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func setChaoxingCreds(c *gin.Context) {
	ctx := credential.WithSystemCredsMap(c.Request.Context(), credential.SystemCredsMap{
		"chaoxing": {Account: "stu", Password: "secret"},
	})
	c.Request = c.Request.WithContext(ctx)
}

const testJWTSecret = "test-jwt-secret"

// TestMain 初始化 gin 与 config：Auth/APIRateLimit 中间件与子系统密码解密依赖 config。
func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	config.SetForTesting(config.Config{
		Auth:     config.AuthConfig{JWTSecret: testJWTSecret},
		Database: config.DatabaseConfig{SysPasswordEncryptKey: "test-chaoxing-key"},
	})
	os.Exit(m.Run())
}

// ---------- 依赖替身 ----------

// stubChaoxingGateway 学习通网关替身，各方法可配置返回。
type stubChaoxingGateway struct {
	fetchCourses []byte
	fetchErr     error
	fetchMyWork  func() ([]byte, error)
	fetchTask    func(courseID, clazzID, cpi string) ([]byte, error)
}

func (g *stubChaoxingGateway) Login(context.Context, string, string) (map[string]string, error) {
	return map[string]string{}, nil
}

func (g *stubChaoxingGateway) FetchAllCourses(context.Context, map[string]string) ([]byte, error) {
	return g.fetchCourses, g.fetchErr
}

func (g *stubChaoxingGateway) FetchMyWork(context.Context, map[string]string) ([]byte, error) {
	if g.fetchMyWork != nil {
		return g.fetchMyWork()
	}
	return nil, g.fetchErr
}

func (g *stubChaoxingGateway) FetchCourseTasks(_ context.Context, _ map[string]string, courseID, clazzID, cpi string) ([]byte, error) {
	if g.fetchTask != nil {
		return g.fetchTask(courseID, clazzID, cpi)
	}
	return nil, g.fetchErr
}

var _ application.Gateway = (*stubChaoxingGateway)(nil)

// stubExtUserRepo 外部系统用户仓库替身。
type stubExtUserRepo struct {
	user *extSysUserDB.SysUser
	err  error
}

func (r *stubExtUserRepo) GetSysUserByUserID(context.Context, string, string) (*extSysUserDB.SysUser, error) {
	return r.user, r.err
}
func (r *stubExtUserRepo) DeleteSysUser(context.Context, string, string) error { return nil }
func (r *stubExtUserRepo) ListSysUsersByUserID(context.Context, string) ([]extSysUserDB.SysUser, error) {
	return nil, nil
}
func (r *stubExtUserRepo) UpsertSysUser(context.Context, string, string, string, string) error {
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
func (s *stubSysCredRepo) SetElectricityCredential(context.Context, map[string]string) error {
	return nil
}

var _ extSysUserCache.SysCredentialRepoInterface = (*stubSysCredRepo)(nil)

// ---------- 构造辅助 ----------

// encryptPwd 用真实加密实现生成密文，保证 resolveChaoxingCreds 走真实解密路径。
func encryptPwd(t *testing.T, plain string) string {
	t.Helper()
	enc, err := credential.EncryptSysPassword(plain)
	require.NoError(t, err)
	return enc
}

// newChaoxingHandler 构造注入替身的 Handler；cred 非 nil 时预置学习通凭证。
func newChaoxingHandler(gw application.Gateway, user *extSysUserDB.SysUser, userErr error, cred *stubSysCredRepo) *Handler {
	if cred == nil {
		cred = newStubSysCredRepo()
	}
	return NewHandler(application.NewService(gw, cred, credential.NewResolver(&stubExtUserRepo{user: user, err: userErr}), oplog.NewRecorder()))
}

// boundUserWithCred 构造已绑定用户 + 已缓存凭证（key 为用户名|sysCode）。
func boundUserWithCred(t *testing.T) (*extSysUserDB.SysUser, *stubSysCredRepo) {
	t.Helper()
	cred := newStubSysCredRepo()
	raw, err := json.Marshal(map[string]string{"cx_cookie": "v1"})
	require.NoError(t, err)
	cred.store["stu|"+extSysUserCache.ChaoxingSysCode] = &extSysUserCache.SysCredential{Token: string(raw)}
	return &extSysUserDB.SysUser{Username: "stu", Password: encryptPwd(t, "secret")}, cred
}

// newGinContext 构造直接调用 handler 的 gin 上下文；userID 为空时不注入（模拟未认证）。
func newGinContext(t *testing.T, target, userID string) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, target, nil)
	if userID != "" {
		c.Set(middleware.ContextKeyUserID, userID)
	}
	return c, rec
}

var chaoxingTestCreds = credential.SystemCredsMap{"chaoxing": {Account: "stu", Password: "secret"}}

// newGinContextWithCreds 同 newGinContext 但额外注入子系统凭证。
func newGinContextWithCreds(t *testing.T, target, userID string) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	c, rec := newGinContext(t, target, userID)
	ctx := credential.WithSystemCredsMap(c.Request.Context(), chaoxingTestCreds)
	c.Request = c.Request.WithContext(ctx)
	return c, rec
}

// decodeResponse 解析统一响应结构。
func decodeResponse(t *testing.T, rec *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var resp response.Response
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	return resp
}

// ---------- GetCourses ----------

func TestGetCourses_Unauthorized(t *testing.T) {
	c, rec := newGinContext(t, "/chaoxing/courses", "")
	newChaoxingHandler(&stubChaoxingGateway{}, nil, nil, nil).GetCourses(c)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
	require.Equal(t, "UNAUTHORIZED", decodeResponse(t, rec).ErrorCode)
}

func TestGetCourses_Success(t *testing.T) {
	user, cred := boundUserWithCred(t)
	gw := &stubChaoxingGateway{fetchCourses: []byte(
		`<html><ul><li courseId="1001" clazzId="2001" personId="3001"><span class="course-name" title="高等数学">高等数学</span></li></ul></html>`,
	)}
	c, rec := newGinContextWithCreds(t, "/chaoxing/courses", "u1")

	newChaoxingHandler(gw, user, nil, cred).GetCourses(c)

	require.Equal(t, http.StatusOK, rec.Code)
	resp := decodeResponse(t, rec)
	require.Equal(t, 200, resp.Code)
}

func TestGetCourses_NotBound(t *testing.T) {
	c, rec := newGinContext(t, "/chaoxing/courses", "u1")
	newChaoxingHandler(&stubChaoxingGateway{}, nil, dbutil.ErrNotFound, nil).GetCourses(c)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Equal(t, "NOT_BOUND", decodeResponse(t, rec).ErrorCode)
}

func TestGetCourses_UpstreamError(t *testing.T) {
	user, cred := boundUserWithCred(t)
	gw := &stubChaoxingGateway{fetchErr: errors.New("upstream down")}
	c, rec := newGinContextWithCreds(t, "/chaoxing/courses", "u1")

	newChaoxingHandler(gw, user, nil, cred).GetCourses(c)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.Equal(t, "UPSTREAM_ERROR", decodeResponse(t, rec).ErrorCode)
}

// ---------- GetWorks / GetUnfinished ----------

const myWorkHTML = `<html><body><ul>
	<li onclick="goTask(this);" data="d1">
		<a aria-label="作业名称第一章习题作业状态未提交所属课程高等数学">第一章习题</a>
		<p>第一章习题</p><span aria-hidden="true">未提交</span>
	</li>
	<li onclick="goTask(this);" data="d2">
		<a aria-label="作业名称听力作业作业状态未交所属课程大学英语">听力作业</a>
		<p>听力作业</p><span aria-hidden="true">未交</span>
	</li>
</ul></body></html>`

func TestGetWorks_Success(t *testing.T) {
	user, cred := boundUserWithCred(t)
	gw := &stubChaoxingGateway{fetchMyWork: func() ([]byte, error) { return []byte(myWorkHTML), nil }}
	c, rec := newGinContextWithCreds(t, "/chaoxing/works", "u1")

	newChaoxingHandler(gw, user, nil, cred).GetWorks(c)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, 200, decodeResponse(t, rec).Code)
}

func TestGetWorks_Unauthorized(t *testing.T) {
	c, rec := newGinContext(t, "/chaoxing/works", "")
	newChaoxingHandler(&stubChaoxingGateway{}, nil, nil, nil).GetWorks(c)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
	require.Equal(t, "UNAUTHORIZED", decodeResponse(t, rec).ErrorCode)
}

func TestGetUnfinished_Success(t *testing.T) {
	user, cred := boundUserWithCred(t)
	gw := &stubChaoxingGateway{fetchMyWork: func() ([]byte, error) { return []byte(myWorkHTML), nil }}
	c, rec := newGinContextWithCreds(t, "/chaoxing/unfinished", "u1")

	newChaoxingHandler(gw, user, nil, cred).GetUnfinished(c)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, 200, decodeResponse(t, rec).Code)
}

func TestGetUnfinished_UpstreamError(t *testing.T) {
	user, cred := boundUserWithCred(t)
	gw := &stubChaoxingGateway{fetchMyWork: func() ([]byte, error) { return nil, errors.New("upstream down") }}
	c, rec := newGinContextWithCreds(t, "/chaoxing/unfinished", "u1")

	newChaoxingHandler(gw, user, nil, cred).GetUnfinished(c)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.Equal(t, "UPSTREAM_ERROR", decodeResponse(t, rec).ErrorCode)
}

// ---------- GetCourseWorks ----------

func TestGetCourseWorks_Success(t *testing.T) {
	user, cred := boundUserWithCred(t)
	gw := &stubChaoxingGateway{fetchTask: func(courseID, clazzID, cpi string) ([]byte, error) {
		require.Equal(t, "c1", courseID)
		require.Equal(t, "cl1", clazzID)
		require.Equal(t, "cpi-1", cpi)
		return []byte(`<html><ul><li onclick="goTask(this);" data1="53952991"><div role="text"><p>第六章 客观选择题</p><span>未交</span></div></li></ul></html>`), nil
	}}
	c, rec := newGinContextWithCreds(t, "/chaoxing/course-works?courseId=c1&classId=cl1&cpi=cpi-1", "u1")

	newChaoxingHandler(gw, user, nil, cred).GetCourseWorks(c)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, 200, decodeResponse(t, rec).Code)
}

func TestGetCourseWorks_MissingParam(t *testing.T) {
	user, cred := boundUserWithCred(t)
	c, rec := newGinContext(t, "/chaoxing/course-works", "u1")

	newChaoxingHandler(&stubChaoxingGateway{}, user, nil, cred).GetCourseWorks(c)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Equal(t, "BAD_REQUEST", decodeResponse(t, rec).ErrorCode)
}

func TestGetCourseWorks_Unauthorized(t *testing.T) {
	c, rec := newGinContext(t, "/chaoxing/course-works", "")
	newChaoxingHandler(&stubChaoxingGateway{}, nil, nil, nil).GetCourseWorks(c)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
	require.Equal(t, "UNAUTHORIZED", decodeResponse(t, rec).ErrorCode)
}

// ---------- 路由注册与可达性 ----------

func TestRegisterRoutes_ChaoxingRoutesRegistered(t *testing.T) {
	r := gin.New()
	RegisterRoutes(NewHandler(nil))(r)

	var got []string
	for _, rt := range r.Routes() {
		got = append(got, rt.Method+" "+rt.Path)
	}
	require.Contains(t, got, "GET /chaoxing/courses")
	require.Contains(t, got, "GET /chaoxing/works")
	require.Contains(t, got, "GET /chaoxing/unfinished")
	require.Contains(t, got, "GET /chaoxing/course-works")
}

// authToken 生成测试 JWT（与 TestMain 注入的密钥一致）。
func authToken(t *testing.T) string {
	t.Helper()
	token, err := jwt.GenerateToken("u1", "u1", testJWTSecret)
	require.NoError(t, err)
	return token
}

// doRequest 向 engine 发请求并返回响应记录器。
func doRequest(t *testing.T, engine *gin.Engine, method, target, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	// 注入子系统凭证到请求头（模拟前端发送）
	credsJSON, _ := json.Marshal(chaoxingTestCreds)
	req.Header.Set("X-System-Creds", base64.StdEncoding.EncodeToString(credsJSON))
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

// TestChaoxingRoutes_EndToEnd 走完整路由链验证可达性与认证中间件。
func TestChaoxingRoutes_EndToEnd(t *testing.T) {
	user, cred := boundUserWithCred(t)
	gw := &stubChaoxingGateway{fetchCourses: []byte(
		`<html><ul><li courseId="1001" clazzId="2001" personId="3001"><span class="course-name" title="高等数学">高等数学</span></li></ul></html>`,
	)}
	engine := gin.New()
	engine.Use(middleware.SystemCredsMiddleware())
	RegisterRoutes(newChaoxingHandler(gw, user, nil, cred))(engine)

	rec := doRequest(t, engine, http.MethodGet, "/chaoxing/courses", "")
	require.Equal(t, http.StatusUnauthorized, rec.Code)
	rec = doRequest(t, engine, http.MethodGet, "/chaoxing/courses", authToken(t))
	require.Equal(t, http.StatusOK, rec.Code)
}
