package interfaces

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/jwxt/application"
	jwxtDomain "github.com/domye/campus/internal/jwxt/domain"
	"github.com/domye/campus/internal/shared/oplog"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/middleware"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	jwxtCache "github.com/domye/campus/storage/redis/jwxt"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMain 初始化配置：Service 内解密子系统密码依赖 config.GetConfig()，未初始化会 os.Exit(1)。
func TestMain(m *testing.M) {
	config.SetForTesting(config.Config{
		Database: config.DatabaseConfig{SysPasswordEncryptKey: "test-jwxt-key"},
	})
	m.Run()
}

// ---------- JwxtGateway 替身 ----------

// stubJwxtGateway 可配置的教务网关替身，doFunc 返回预设响应或错误。
// stubVpnLoginAdapter VPN 登录 adapter 替身。
type stubVpnLoginAdapter struct{}

func (a *stubVpnLoginAdapter) LoginVPN(_ context.Context, _, _, _, _, _ string) (map[string]string, error) {
	return nil, nil
}

func (a *stubVpnLoginAdapter) JwxtRequest(_ context.Context, _ jwxtDomain.JwxtProxyRequest) ([]byte, error) {
	return nil, nil
}

// stubVpnAppAdapter jwxtapp adapter 替身。
type stubVpnAppAdapter struct {
	token    string
	tokenErr error
	body     []byte
	bodyErr  error
}

func (a *stubVpnAppAdapter) LoginJwxtApp(_ context.Context, _, _, _ string) (string, error) {
	return a.token, a.tokenErr
}

func (a *stubVpnAppAdapter) JwxtAppRequest(_ context.Context, _, _, _, _ string, _ url.Values, _ string) ([]byte, error) {
	return a.body, a.bodyErr
}

type stubJwxtGateway struct {
	loginCookies map[string]string
	loginErr     error
	doFunc       func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error)
}

func (g *stubJwxtGateway) JwxtLogin(_ context.Context, _, _ string) (map[string]string, error) {
	return g.loginCookies, g.loginErr
}

func (g *stubJwxtGateway) DoRequest(_ context.Context, cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
	return g.doFunc(cookies, method, path, params)
}

func (g *stubJwxtGateway) Logout(context.Context, map[string]string) error { return nil }

var _ application.JwxtGateway = (*stubJwxtGateway)(nil)

// ---------- VpnSessionManager 替身 ----------

// stubVpnSessionManager jwxtapp 通道所需 VPN 会话管理器替身，仅实现 jwxt 用到的分支。
type stubVpnSessionManager struct {
	loginJwxtAppToken string
	loginJwxtAppErr   error
	appBody           []byte
	appErr            error
}

func (v *stubVpnSessionManager) EnsureSession(context.Context, string, string, string) (map[string]string, error) {
	return nil, nil
}

func (v *stubVpnSessionManager) SyncCookies(context.Context, string, string, string, map[string]string, string, string, string) map[string]string {
	return nil
}

func (v *stubVpnSessionManager) ForceSyncCookies(context.Context, string, string, string, map[string]string, string, string, string) map[string]string {
	return nil
}

func (v *stubVpnSessionManager) GetLocation(context.Context, map[string]string, string) (string, error) {
	return "", nil
}

func (v *stubVpnSessionManager) ProxyRaw(context.Context, string, string, map[string]string, map[string]string, map[string]string) ([]byte, error) {
	return nil, nil
}

func (v *stubVpnSessionManager) Proxy(context.Context, vpncasApp.VpnProxyRequest) ([]byte, error) {
	return nil, nil
}

func (v *stubVpnSessionManager) LoginVPN(context.Context, string, string) (map[string]string, error) {
	return nil, nil
}

func (v *stubVpnSessionManager) LoginJwxtApp(context.Context, string, string) (string, error) {
	return v.loginJwxtAppToken, v.loginJwxtAppErr
}

func (v *stubVpnSessionManager) JwxtAppRequest(context.Context, string, string, string, url.Values, string) ([]byte, error) {
	return v.appBody, v.appErr
}

func (v *stubVpnSessionManager) LoginDrCom(context.Context, string, string) (map[string]string, error) {
	return nil, nil
}

func (v *stubVpnSessionManager) DrComRequest(context.Context, string, string, string, string, url.Values) ([]byte, error) {
	return nil, nil
}

func (v *stubVpnSessionManager) FreshCookies(context.Context, string, string, string) (map[string]string, error) {
	return nil, nil
}

func (v *stubVpnSessionManager) SaveCookiesWithCode(context.Context, string, string, map[string]string) error {
	return nil
}

func (v *stubVpnSessionManager) DeleteCredential(context.Context, string, string) error {
	return nil
}

func (v *stubVpnSessionManager) LoginAndSync(context.Context, vpncasApp.LoginSyncRequest) (map[string]string, error) {
	return nil, nil
}

var _ vpncasApp.VpnSessionManager = (*stubVpnSessionManager)(nil)

// ---------- ExtUserRepoInterface 替身 ----------

// stubExtUserRepo 按 (userID, sysCode) 存储绑定记录的内存替身。
type stubExtUserRepo struct {
	byUserID map[string]*extSysUserDB.SysUser
}

func newStubExtUserRepo() *stubExtUserRepo {
	return &stubExtUserRepo{byUserID: make(map[string]*extSysUserDB.SysUser)}
}

func (r *stubExtUserRepo) add(user *extSysUserDB.SysUser) {
	r.byUserID[user.UserID+"|"+user.SysCode] = user
}

func (r *stubExtUserRepo) GetSysUserByUserID(_ context.Context, userID, sysCode string) (*extSysUserDB.SysUser, error) {
	if u, ok := r.byUserID[userID+"|"+sysCode]; ok {
		return u, nil
	}
	return nil, errors.New("not found")
}

func (r *stubExtUserRepo) GetSysUserByUsername(_ context.Context, username, sysCode string) (*extSysUserDB.SysUser, error) {
	return nil, errors.New("not found")
}

func (r *stubExtUserRepo) UpsertSysUser(context.Context, string, string, string, string) error {
	return nil
}

func (r *stubExtUserRepo) DeleteSysUser(context.Context, string, string) error { return nil }

func (r *stubExtUserRepo) ListSysUsersByUserID(context.Context, string) ([]extSysUserDB.SysUser, error) {
	return nil, nil
}

func (r *stubExtUserRepo) UpdateVpnEnabled(context.Context, string, string, *bool) error { return nil }

var _ extSysUserDB.ExtUserRepoInterface = (*stubExtUserRepo)(nil)

// ---------- SysCredentialRepoInterface 替身 ----------

// stubSysCredRepo 有状态凭证仓库替身（key 为 userID|sysCode，token 为 JSON 序列化 cookies）。
type stubSysCredRepo struct {
	store map[string]*extSysUserCache.SysCredential
}

func newStubSysCredRepo() *stubSysCredRepo {
	return &stubSysCredRepo{store: make(map[string]*extSysUserCache.SysCredential)}
}

func (s *stubSysCredRepo) Get(_ context.Context, userID, sysCode string) (*extSysUserCache.SysCredential, error) {
	return s.store[userID+"|"+sysCode], nil
}

func (s *stubSysCredRepo) Set(_ context.Context, userID, sysCode, token string) error {
	s.store[userID+"|"+sysCode] = &extSysUserCache.SysCredential{Token: token, UpdatedAt: time.Now().Unix()}
	return nil
}

func (s *stubSysCredRepo) Delete(context.Context, string, string) error {
	return nil
}

func (s *stubSysCredRepo) All(context.Context, string) (extSysUserCache.SysCredentials, error) {
	return nil, nil
}

func (s *stubSysCredRepo) GetElectricityCredential(context.Context) (map[string]string, error) {
	return nil, nil
}

func (s *stubSysCredRepo) SetElectricityCredential(context.Context, map[string]string) error {
	return nil
}

var _ extSysUserCache.SysCredentialRepoInterface = (*stubSysCredRepo)(nil)

// ---------- JwxtCacheRepoInterface 替身 ----------

// stubJwxtCache 缓存替身：预先置入某类数据后，对应 Get 命中直接回填，未置入则返回 miss。
type stubJwxtCache struct {
	exams        []application.JwxtExamScheduleResponse
	trainingPlan []application.JwxtTrainingPlanItem
	textbooks    []application.JwxtTextbookItem
	rankProof    *application.JwxtRankingProofResponse
}

func (c *stubJwxtCache) GetExam(_ context.Context, _, _ string, dest any) error {
	if c.exams == nil {
		return errors.New("miss")
	}
	*(dest.(*[]application.JwxtExamScheduleResponse)) = c.exams
	return nil
}

func (c *stubJwxtCache) SetExam(context.Context, string, string, any, time.Duration) error {
	return nil
}

func (c *stubJwxtCache) GetTrainingPlan(_ context.Context, _ string, dest any) error {
	if c.trainingPlan == nil {
		return errors.New("miss")
	}
	*(dest.(*[]application.JwxtTrainingPlanItem)) = c.trainingPlan
	return nil
}

func (c *stubJwxtCache) SetTrainingPlan(context.Context, string, any, time.Duration) error {
	return nil
}

func (c *stubJwxtCache) GetTextbook(_ context.Context, _, _ string, dest any) error {
	if c.textbooks == nil {
		return errors.New("miss")
	}
	*(dest.(*[]application.JwxtTextbookItem)) = c.textbooks
	return nil
}

func (c *stubJwxtCache) SetTextbook(context.Context, string, string, any, time.Duration) error {
	return nil
}

func (c *stubJwxtCache) GetRankingProof(_ context.Context, _ string, dest any) error {
	if c.rankProof == nil {
		return errors.New("miss")
	}
	*(dest.(*application.JwxtRankingProofResponse)) = *c.rankProof
	return nil
}

func (c *stubJwxtCache) SetRankingProof(context.Context, string, any, time.Duration) error {
	return nil
}

func (c *stubJwxtCache) GetBuildingSchedule(_ context.Context, _, _, _ string, dest any) error {
	return nil
}

func (c *stubJwxtCache) SetBuildingSchedule(context.Context, string, string, string, any, time.Duration) error {
	return nil
}

var _ jwxtCache.JwxtCacheRepoInterface = (*stubJwxtCache)(nil)

// ---------- 测试辅助 ----------

// apiResp 统一响应结构（与 pkg/response.Response 对齐）。
type apiResp struct {
	Code      int             `json:"code"`
	ErrorCode string          `json:"errorCode"`
	Message   string          `json:"message"`
	Data      json.RawMessage `json:"data"`
}

// perform 以 gin 测试上下文执行 handler 方法，预置 userID（模拟 Auth 中间件已放行）。
func perform(h func(c *gin.Context), method, target string, body io.Reader) (*httptest.ResponseRecorder, *apiResp) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(method, target, body)
	c.Set(middleware.ContextKeyUserID, "u1")
	h(c)

	var resp apiResp
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return w, &resp
}

var jwxtTestCreds = credential.SystemCredsMap{
	"jwxt":   {Account: "20260001", Password: "pass"},
	"vpncas": {Account: "20260001", Password: "vpnpass"},
}

// performWithCreds 同 perform 但额外注入子系统凭证。
func performWithCreds(h func(c *gin.Context), method, target string, body io.Reader) (*httptest.ResponseRecorder, *apiResp) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(method, target, body)
	c.Set(middleware.ContextKeyUserID, "u1")
	ctx := credential.WithSystemCredsMap(c.Request.Context(), jwxtTestCreds)
	c.Request = c.Request.WithContext(ctx)
	h(c)

	var resp apiResp
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return w, &resp
}

// newJwxtHandler 构造带默认直连 stubs 的 Handler；返回 handler 与可变替身（按需配置）。
// vpn 传真实 nil 接口（非 typed nil）表示未配置智慧校园（vpnCasService=nil）。
func newJwxtHandler(gateway *stubJwxtGateway, repo *stubExtUserRepo, cache *stubJwxtCache, vpn vpncasApp.VpnSessionManager, opts ...application.VpnAppAdapter) *Handler {
	appAdapter := application.VpnAppAdapter(&stubVpnAppAdapter{})
	if len(opts) > 0 {
		appAdapter = opts[0]
	}
	svc := application.NewService(gateway, vpn, &stubVpnLoginAdapter{}, appAdapter, credential.NewResolver(repo), newStubSysCredRepo(), cache, false, oplog.NewRecorder())
	return NewHandler(svc)
}

// withJwxtBinding 在替身仓储中登记一条教务绑定记录（密码加密）。
func withJwxtBinding(t *testing.T, repo *stubExtUserRepo, userID, account string) {
	t.Helper()
	enc, err := credential.EncryptSysPassword("pass123")
	require.NoError(t, err)
	repo.add(&extSysUserDB.SysUser{UserID: userID, SysCode: extSysUserCache.JwxtSysCode, Username: account, Password: enc})
}

// ---------- 路由注册 ----------

// TestRegisterRoutes_JwxtPaths 路由注册后 /jwxt/* 各查询路由可达。
func TestRegisterRoutes_JwxtPaths(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterRoutes(NewHandler(&application.Service{}))(r)

	want := []string{
		"/jwxt/grades",
		"/jwxt/grades/detail",
		"/jwxt/exam",
		"/jwxt/course",
		"/jwxt/training-plan",
		"/jwxt/textbooks",
		"/jwxt/ranking",
	}
	routes := r.Routes()
	got := make(map[string]bool, len(routes))
	for _, rt := range routes {
		got[rt.Path] = true
	}
	for _, p := range want {
		assert.True(t, got[p], "路由未注册: %s", p)
	}
}

// ---------- 教材 ----------

func TestGetJwxtTextbooks_Success(t *testing.T) {
	cache := &stubJwxtCache{textbooks: []application.JwxtTextbookItem{{CourseName: "高等数学"}}}
	h := newJwxtHandler(&stubJwxtGateway{}, newStubExtUserRepo(), cache, nil)

	w, resp := perform(h.GetJwxtTextbooks, http.MethodGet, "/jwxt/textbooks?xnxqid=2025-2026-1", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.NotEmpty(t, resp.Data)
}

func TestGetJwxtTextbooks_UpstreamError(t *testing.T) {
	gateway := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(map[string]string, string, string, map[string]string) ([]byte, string, error) {
			return nil, "", errors.New("upstream down")
		},
	}
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(gateway, repo, &stubJwxtCache{}, nil)

	w, resp := perform(h.GetJwxtTextbooks, http.MethodGet, "/jwxt/textbooks", nil)
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, "UPSTREAM_ERROR", resp.ErrorCode)
}

// ---------- 成绩 ----------

// gradesHTML 成绩列表页最小 HTML 样本（对应 ParserJwxtGradesBytes 的 #dataList 结构）。
const gradesHTML = `<html><body><table id="dataList"><tr><th>序号</th><th>学期</th><th>课号</th><th>课程名称</th><th>分组</th><th>成绩</th><th>标记</th><th>学分</th><th>学时</th><th>绩点</th><th>重修学期</th><th>考试方式</th><th>考试性质</th><th>课程属性</th><th>课程性质</th><th>选课类型</th></tr><tr><td>1</td><td>2024-2025-1</td><td>CODE1</td><td>高等数学</td><td></td><td><a href="pscj_list.do?jx0404id=j1&amp;cj0708id=c1">95</a></td><td></td><td>3.0</td><td>48</td><td>4.0</td><td></td><td>考试</td><td>正常</td><td>必修</td><td>理论</td><td></td></tr></table></body></html>`

func TestGetJwxtGrades_Success(t *testing.T) {
	gateway := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(map[string]string, string, string, map[string]string) ([]byte, string, error) {
			return []byte(gradesHTML), "", nil
		},
	}
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(gateway, repo, &stubJwxtCache{trainingPlan: []application.JwxtTrainingPlanItem{}}, nil)

	w, resp := performWithCreds(h.GetJwxtGrades, http.MethodGet, "/jwxt/grades", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "高等数学")
}

func TestGetJwxtGrades_NotBound(t *testing.T) {
	h := newJwxtHandler(&stubJwxtGateway{}, newStubExtUserRepo(), &stubJwxtCache{}, nil)

	w, resp := perform(h.GetJwxtGrades, http.MethodGet, "/jwxt/grades", nil)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "NOT_BOUND", resp.ErrorCode)
}

func TestGetJwxtGrades_SessionExpiredUpstream(t *testing.T) {
	// 上游持续返回登录页，Service 重试后最终判定 UNAUTHORIZED → 401。
	gateway := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(map[string]string, string, string, map[string]string) ([]byte, string, error) {
			return []byte("<title>登录</title>"), "", nil
		},
	}
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(gateway, repo, &stubJwxtCache{trainingPlan: []application.JwxtTrainingPlanItem{}}, nil)

	w, resp := performWithCreds(h.GetJwxtGrades, http.MethodGet, "/jwxt/grades", nil)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	// 上游会话耗尽 → UPSTREAM_SESSION_EXHAUSTED（不能是 UNAUTHORIZED，否则客户端会登出 App）。
	require.Equal(t, "UPSTREAM_SESSION_EXHAUSTED", resp.ErrorCode)
}

// ---------- 成绩明细 ----------

func TestGetJwxtGradeDetail_MissingParam(t *testing.T) {
	h := newJwxtHandler(&stubJwxtGateway{}, newStubExtUserRepo(), &stubJwxtCache{}, nil)

	w, resp := perform(h.GetJwxtGradeDetail, http.MethodGet, "/jwxt/grades/detail?jx0404id=j1", nil)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "MISSING_PARAM", resp.ErrorCode)
}

func TestGetJwxtGradeDetail_Success(t *testing.T) {
	const detailHTML = `<html><body><table id="dataList"><tr><th>序号</th><th>期末成绩</th><th>比例</th><th>实验</th><th>比例</th><th>平时</th><th>比例</th><th>总成绩</th></tr><tr><td>1</td><td>90</td><td>0.5</td><td>85</td><td>0.2</td><td>95</td><td>0.3</td><td>88</td></tr></table></body></html>`
	gateway := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(map[string]string, string, string, map[string]string) ([]byte, string, error) {
			return []byte(detailHTML), "", nil
		},
	}
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(gateway, repo, &stubJwxtCache{}, nil)

	w, resp := performWithCreds(h.GetJwxtGradeDetail, http.MethodGet, "/jwxt/grades/detail?jx0404id=j1&cj0708id=c1&zcj=88", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "88")
}

func TestGetJwxtGradeDetail_UpstreamError(t *testing.T) {
	gateway := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(map[string]string, string, string, map[string]string) ([]byte, string, error) {
			return nil, "", errors.New("upstream down")
		},
	}
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(gateway, repo, &stubJwxtCache{}, nil)

	w, resp := perform(h.GetJwxtGradeDetail, http.MethodGet, "/jwxt/grades/detail?jx0404id=j1&cj0708id=c1&zcj=88", nil)
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, "UPSTREAM_ERROR", resp.ErrorCode)
}

// ---------- 考试安排 ----------

func TestGetJwxtExamSchedule_Success(t *testing.T) {
	cache := &stubJwxtCache{exams: []application.JwxtExamScheduleResponse{{CourseName: "高数", ExamTime: "2099-01-01 09:00"}}}
	h := newJwxtHandler(&stubJwxtGateway{}, newStubExtUserRepo(), cache, nil)

	w, resp := perform(h.GetJwxtExamSchedule, http.MethodGet, "/jwxt/exam", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "高数")
}

func TestGetJwxtExamSchedule_NotBound(t *testing.T) {
	h := newJwxtHandler(&stubJwxtGateway{}, newStubExtUserRepo(), &stubJwxtCache{}, nil)

	w, resp := perform(h.GetJwxtExamSchedule, http.MethodGet, "/jwxt/exam", nil)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "NOT_BOUND", resp.ErrorCode)
}

// ---------- 培养方案 ----------

func TestGetJwxtTrainingPlan_Success(t *testing.T) {
	cache := &stubJwxtCache{trainingPlan: []application.JwxtTrainingPlanItem{{CourseName: "大学物理"}}}
	h := newJwxtHandler(&stubJwxtGateway{}, newStubExtUserRepo(), cache, nil)

	w, resp := perform(h.GetJwxtTrainingPlan, http.MethodGet, "/jwxt/training-plan", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "大学物理")
}

func TestGetJwxtTrainingPlan_UpstreamError(t *testing.T) {
	gateway := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(map[string]string, string, string, map[string]string) ([]byte, string, error) {
			return nil, "", errors.New("upstream down")
		},
	}
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(gateway, repo, &stubJwxtCache{}, nil)

	w, resp := performWithCreds(h.GetJwxtTrainingPlan, http.MethodGet, "/jwxt/training-plan", nil)
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, "UPSTREAM_ERROR", resp.ErrorCode)
}

// ---------- 课程表 ----------

// classScheduleHTML 课表页最小 HTML 样本（对应 ParseClassSchedule 的 #kbtable 结构）。
const classScheduleHTML = `<html><body><table id="kbtable"><tr><th></th><th>星期一</th></tr><tr><th>第1-2节</th><td><div class="kbcontent">高等数学<br/><font title='老师'>张三</font><br/><font title='周次(节次)'>1-16(周)[01-02节]</font><br/><font title='教室'>A101</font></div></td></tr></table></body></html>`

func TestGetJwxtClassSchedule_Success(t *testing.T) {
	gateway := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(map[string]string, string, string, map[string]string) ([]byte, string, error) {
			return []byte(classScheduleHTML), "", nil
		},
	}
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(gateway, repo, &stubJwxtCache{}, nil)

	w, resp := performWithCreds(h.GetJwxtMySchedule, http.MethodGet, "/jwxt/course", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "高等数学")
}

func TestGetJwxtClassSchedule_UpstreamError(t *testing.T) {
	gateway := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(map[string]string, string, string, map[string]string) ([]byte, string, error) {
			return nil, "", errors.New("upstream down")
		},
	}
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(gateway, repo, &stubJwxtCache{}, nil)

	w, resp := performWithCreds(h.GetJwxtMySchedule, http.MethodGet, "/jwxt/course", nil)
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, "UPSTREAM_ERROR", resp.ErrorCode)
}

// ---------- 排名证明 ----------

func TestGetJwxtRankingProof_Success(t *testing.T) {
	cache := &stubJwxtCache{rankProof: &application.JwxtRankingProofResponse{MajorRank: "1"}}
	h := newJwxtHandler(&stubJwxtGateway{}, newStubExtUserRepo(), cache, nil)

	w, resp := perform(h.GetJwxtRankingProof, http.MethodGet, "/jwxt/ranking", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "1")
}

func TestGetJwxtRankingProof_UpstreamError(t *testing.T) {
	gateway := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(map[string]string, string, string, map[string]string) ([]byte, string, error) {
			return nil, "", errors.New("upstream down")
		},
	}
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(gateway, repo, &stubJwxtCache{}, nil)

	w, resp := perform(h.GetJwxtRankingProof, http.MethodGet, "/jwxt/ranking", nil)
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, "UPSTREAM_ERROR", resp.ErrorCode)
}

// ---------- jwxtapp 成绩 ----------

func TestGetJwxtAppGrades_Success(t *testing.T) {
	vpn := &stubVpnSessionManager{}
	appAdapter := &stubVpnAppAdapter{
		body: []byte(`{"code":"1","data":[{"studentID":"1","name":"张三","achievement":[{"courseName":"高数","fraction":"95"}]}]}`),
	}
	repo := newStubExtUserRepo()
	withVpnBinding(t, repo, "u1", "vpn1")
	h := newJwxtHandler(&stubJwxtGateway{}, repo, &stubJwxtCache{}, vpn, appAdapter)

	w, resp := performWithCreds(h.GetJwxtAppGrades, http.MethodGet, "/jwxt/app/grades", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "张三")
}

func TestGetJwxtAppGrades_ChannelDisabled(t *testing.T) {
	// 未配置智慧校园（vpnCasService=nil）时 jwxtapp 通道不可用 → 500 UPSTREAM_ERROR。
	h := newJwxtHandler(&stubJwxtGateway{}, newStubExtUserRepo(), &stubJwxtCache{}, nil)

	w, resp := perform(h.GetJwxtAppGrades, http.MethodGet, "/jwxt/app/grades", nil)
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, "UPSTREAM_ERROR", resp.ErrorCode)
}

// ---------- jwxtapp 课表 ----------

func TestGetJwxtAppSchedule_Success(t *testing.T) {
	vpn := &stubVpnSessionManager{}
	appAdapter := &stubVpnAppAdapter{
		body: []byte(`{"code":"1","data":[{"courseName":"高等数学"}]}`),
	}
	repo := newStubExtUserRepo()
	withVpnBinding(t, repo, "u1", "vpn1")
	h := newJwxtHandler(&stubJwxtGateway{}, repo, &stubJwxtCache{}, vpn, appAdapter)

	w, resp := performWithCreds(h.GetJwxtAppSchedule, http.MethodGet, "/jwxt/app/course", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "高等数学")
}

func TestGetJwxtAppSchedule_ChannelDisabled(t *testing.T) {
	h := newJwxtHandler(&stubJwxtGateway{}, newStubExtUserRepo(), &stubJwxtCache{}, nil)

	w, resp := perform(h.GetJwxtAppSchedule, http.MethodGet, "/jwxt/app/course", nil)
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, "UPSTREAM_ERROR", resp.ErrorCode)
}

// withVpnBinding 在替身仓储中登记 VPN 绑定记录（jwxtapp 通道 resolveVpnByUserID 使用）。
func withVpnBinding(t *testing.T, repo *stubExtUserRepo, userID, account string) {
	t.Helper()
	enc, err := credential.EncryptSysPassword("vpnpass")
	require.NoError(t, err)
	repo.add(&extSysUserDB.SysUser{UserID: userID, SysCode: extSysUserCache.VpnCasSysCode, Username: account, Password: enc})
}

// ---------- 实体课表查询（班级/教师/教室/课程） ----------

// scheduleTableHTML 实体课表最小样本（表头2行 + 1数据行，对应 ParseScheduleTable 结构）。
const scheduleTableHTML = `<html><body><table id="kbtable"><tr><th></th><th colspan="6">星期一</th></tr><tr><td>实体\节次</td><td>0102</td><td>0304</td></tr><tr><td>实体A</td><td><div class="kbcontent1">课程甲实体A<br>李四<br>(1-16周)<br>教1-101</div></td><td></td></tr></table></body></html>`

func TestGetJwxtClassScheduleQuery_Success(t *testing.T) {
	gateway := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(map[string]string, string, string, map[string]string) ([]byte, string, error) {
			return []byte(scheduleTableHTML), "", nil
		},
	}
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(gateway, repo, &stubJwxtCache{}, nil)

	w, resp := performWithCreds(h.GetJwxtClassScheduleQuery, http.MethodGet,
		"/jwxt/class-schedule?semester=2024-2025-1&department=10&grade=2024&major=1004&class_name=242", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "课程甲实体A")
	assert.Contains(t, string(resp.Data), "实体A")
}

func TestGetJwxtClassScheduleQuery_MissingParam(t *testing.T) {
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(&stubJwxtGateway{}, repo, &stubJwxtCache{}, nil)

	// 缺 class_name → 400 参数不完整
	w, resp := perform(h.GetJwxtClassScheduleQuery, http.MethodGet,
		"/jwxt/class-schedule?semester=2024-2025-1&department=10&grade=2024&major=1004", nil)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "MISSING_PARAM", resp.ErrorCode)
}

func TestGetJwxtTeacherScheduleQuery_Success(t *testing.T) {
	gateway := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(map[string]string, string, string, map[string]string) ([]byte, string, error) {
			return []byte(scheduleTableHTML), "", nil
		},
	}
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(gateway, repo, &stubJwxtCache{}, nil)

	w, resp := performWithCreds(h.GetJwxtTeacherScheduleQuery, http.MethodGet,
		"/jwxt/teacher-schedule?semester=2024-2025-1&teacher_name=张三", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "课程甲实体A")
}

func TestGetJwxtTeacherScheduleQuery_MissingParam(t *testing.T) {
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(&stubJwxtGateway{}, repo, &stubJwxtCache{}, nil)

	// 缺 teacher_name → 400
	w, resp := perform(h.GetJwxtTeacherScheduleQuery, http.MethodGet,
		"/jwxt/teacher-schedule?semester=2024-2025-1", nil)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "MISSING_PARAM", resp.ErrorCode)
}

func TestGetJwxtClassroomScheduleQuery_Success(t *testing.T) {
	gateway := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(map[string]string, string, string, map[string]string) ([]byte, string, error) {
			return []byte(scheduleTableHTML), "", nil
		},
	}
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(gateway, repo, &stubJwxtCache{}, nil)

	w, resp := performWithCreds(h.GetJwxtClassroomScheduleQuery, http.MethodGet,
		"/jwxt/classroom-schedule?semester=2024-2025-1&campus_id=1", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "课程甲实体A")
}

func TestGetJwxtClassroomScheduleQuery_MissingParam(t *testing.T) {
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(&stubJwxtGateway{}, repo, &stubJwxtCache{}, nil)

	w, resp := perform(h.GetJwxtClassroomScheduleQuery, http.MethodGet,
		"/jwxt/classroom-schedule?semester=2024-2025-1", nil)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "MISSING_PARAM", resp.ErrorCode)
}

func TestGetJwxtCourseScheduleQuery_Success(t *testing.T) {
	gateway := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(map[string]string, string, string, map[string]string) ([]byte, string, error) {
			return []byte(scheduleTableHTML), "", nil
		},
	}
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(gateway, repo, &stubJwxtCache{}, nil)

	w, resp := performWithCreds(h.GetJwxtCourseScheduleQuery, http.MethodGet,
		"/jwxt/course-schedule?semester=2024-2025-1&course_name=高等数学", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "课程甲实体A")
}

func TestGetJwxtCourseScheduleQuery_MissingParam(t *testing.T) {
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(&stubJwxtGateway{}, repo, &stubJwxtCache{}, nil)

	w, resp := perform(h.GetJwxtCourseScheduleQuery, http.MethodGet,
		"/jwxt/course-schedule?semester=2024-2025-1", nil)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "MISSING_PARAM", resp.ErrorCode)
}

// ---------- 空教室查询 ----------

// idleClassroomHTML 空教室查询最小样本：7天×6节次完整网格，东教一北101周一第1,2节有课，东教一北102全空。
const idleClassroomHTML = `<html><body><table id="kbtable">
<tr><th></th><th colspan="6">星期一</th><th colspan="6">星期二</th><th colspan="6">星期三</th><th colspan="6">星期四</th><th colspan="6">星期五</th><th colspan="6">星期六</th><th colspan="6">星期日</th></tr>
<tr><td>教室\节次</td><td>0102</td><td>0304</td><td>0506</td><td>0708</td><td>091011</td><td>12</td><td>0102</td><td>0304</td><td>0506</td><td>0708</td><td>091011</td><td>12</td><td>0102</td><td>0304</td><td>0506</td><td>0708</td><td>091011</td><td>12</td><td>0102</td><td>0304</td><td>0506</td><td>0708</td><td>091011</td><td>12</td><td>0102</td><td>0304</td><td>0506</td><td>0708</td><td>091011</td><td>12</td><td>0102</td><td>0304</td><td>0506</td><td>0708</td><td>091011</td><td>12</td><td>0102</td><td>0304</td><td>0506</td><td>0708</td><td>091011</td><td>12</td></tr>
<tr><td>东教一北101</td><td><div class="kbcontent1">高等数学张三<br>(1-16周)<br>241班<br>东教一北101</div></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td></tr>
<tr><td>东教一北102</td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td></tr>
</table></body></html>`

func TestGetJwxtIdleClassroom_Success(t *testing.T) {
	gateway := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(map[string]string, string, string, map[string]string) ([]byte, string, error) {
			return []byte(idleClassroomHTML), "", nil
		},
	}
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(gateway, repo, &stubJwxtCache{}, nil)

	w, resp := performWithCreds(h.GetJwxtIdleClassroom, http.MethodGet,
		"/jwxt/idle-classroom?campus_id=1&building_id=27&date=2026-09-07&section=0102", nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
	assert.Contains(t, string(resp.Data), "东教一北102")
}

func TestGetJwxtIdleClassroom_MissingParam(t *testing.T) {
	repo := newStubExtUserRepo()
	withJwxtBinding(t, repo, "u1", "20260001")
	h := newJwxtHandler(&stubJwxtGateway{}, repo, &stubJwxtCache{}, nil)

	w, resp := perform(h.GetJwxtIdleClassroom, http.MethodGet,
		"/jwxt/idle-classroom?campus_id=1&building_id=27", nil)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "MISSING_PARAM", resp.ErrorCode)
}
