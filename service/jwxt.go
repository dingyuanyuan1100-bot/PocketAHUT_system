package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	"github.com/domye/campus/logger"
	storageRedis "github.com/domye/campus/storage/redis"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	logDB "github.com/domye/campus/storage/database/log"
	"github.com/domye/campus/types"
	"golang.org/x/sync/singleflight"
)

// jwxtLoginSingle 防止并发重复登录教务系统（包级别，按 sysUserAccount 隔离）
var jwxtLoginSingle singleflight.Group

// JwxtGateway 教务系统 HTTP 接口，只负责单次请求，不包含会话管理
type JwxtGateway interface {
	JwxtLogin(ctx context.Context, sysUserAccount, password string) (map[string]string, error)
	DoRequest(ctx context.Context, cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error)
	DoRequestTimeout(ctx context.Context, cookies map[string]string, method, path string, params map[string]string, timeout time.Duration) ([]byte, string, error)
	Logout(ctx context.Context, cookies map[string]string) error
}

// JwxtService 教务系统业务层，负责会话管理和请求编排
type JwxtService struct {
	jwxtClient    JwxtGateway
	vpnCasService *VpnCasService // nil 表示直连模式
}

// NewJwxtService 新建教务系统服务
// vpnCasService 为 nil 时走直连，非 nil 时走 VPN 代理
func NewJwxtService(jwxtClient JwxtGateway, vpnCasService *VpnCasService) JwxtService {
	return JwxtService{jwxtClient: jwxtClient, vpnCasService: vpnCasService}
}

// resolveJwxtCreds 根据用户ID获取教务系统绑定账号并解密密码
func (s JwxtService) resolveJwxtCreds(ctx context.Context, userID string) (sysUserAccount, password string, err error) {
	sysUser, err := extSysUserDB.GetSysUserByUserID(ctx, userID, extSysUserCache.JwxtSysCode)
	if err != nil {
		return "", "", errors.New("未绑定教务系统")
	}
	plainPwd, err := decryptSysPassword(sysUser.Password)
	if err != nil {
		return "", "", fmt.Errorf("密码解密失败: %w", err)
	}
	return sysUser.Username, plainPwd, nil
}

// resolveVPNCreds 查找教务系统用户名对应的 VPN 凭证
func (s JwxtService) resolveVPNCreds(ctx context.Context, sysUserAccount string) (string, string, error) {
	vpnUser, err := extSysUserDB.GetSysUserByUsername(ctx, sysUserAccount, extSysUserCache.VpnCasSysCode)
	if err != nil {
		return "", "", fmt.Errorf("VPN 未绑定: %w", err)
	}
	return vpnUser.Username, vpnUser.Password, nil
}

// buildJwxtVPNURL 构建 jwxt 的 VPN 代理 URL（补充 /jsxsd 前缀 + 查询参数）
func buildJwxtVPNURL(path string, params map[string]string) string {
	info := types.VpnHashMapping["jwxt"]
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if !strings.HasPrefix(path, "/jsxsd") {
		path = "/jsxsd" + path
	}
	u := fmt.Sprintf("%s/%s/%s%s", client.VpnCasBaseURL, info.Protocol, info.Hash, path)
	if len(params) > 0 {
		q := url.Values{}
		for k, v := range params {
			q.Set(k, v)
		}
		u += "?" + q.Encode()
	}
	return u
}

// mergeCookieMaps 合并多个 cookie map（后者覆盖前者）
func mergeCookieMaps(maps ...map[string]string) map[string]string {
	total := 0
	for _, m := range maps {
		total += len(m)
	}
	r := make(map[string]string, total)
	for _, m := range maps {
		for k, v := range m {
			r[k] = v
		}
	}
	return r
}

// jwxtLoginViaVPN 通过 VPN 代理完成教务系统登录，返回合并后的 cookies
func (s JwxtService) jwxtLoginViaVPN(ctx context.Context, sysUserAccount, password string) (map[string]string, error) {
	vpnUser, vpnPass, err := s.resolveVPNCreds(ctx, sysUserAccount)
	if err != nil {
		return nil, err
	}

	vpnClient := s.vpnCasService.Client()

	vpnCookies, err := s.vpnCasService.EnsureSession(ctx, vpnUser, vpnPass)
	if err != nil {
		return nil, fmt.Errorf("VPN 登录失败: %w", err)
	}

	preAuthCookies := s.vpnCasService.SyncCookies(ctx, vpnUser, vpnPass, vpnCookies, "jwxt.ahut.edu.cn", "http", "/")
	if preAuthCookies == nil || preAuthCookies["JSESSIONID"] == "" {
		return nil, errors.New("VPN Cookie 同步失败")
	}

	// 通过 VPN 提交教务系统登录表单
	loginBody, err := vpnClient.ProxyRequest(ctx, "POST",
		buildJwxtVPNURL("/jsxsd/xk/LoginToXk", nil), vpnCookies,
		map[string]string{
			"userAccount": sysUserAccount, "userPassword": "",
			"encoded": client.BuildEncoded(sysUserAccount, password),
			"pwdstr1": "", "pwdstr2": "",
		}, nil)
	if err != nil {
		return nil, fmt.Errorf("登录请求失败: %w", err)
	}

	// VPN 会话过期时清除缓存后重试
	if client.IsVpnLoginPage(loginBody) {
		_ = extSysUserCache.Delete(ctx, vpnUser, extSysUserCache.VpnCasSysCode)
		if vpnCookies, err = s.vpnCasService.EnsureSession(ctx, vpnUser, vpnPass); err != nil {
			return nil, fmt.Errorf("VPN 重新登录失败: %w", err)
		}
		loginBody, err = vpnClient.ProxyRequest(ctx, "POST",
			buildJwxtVPNURL("/jsxsd/xk/LoginToXk", nil), vpnCookies,
			map[string]string{
				"userAccount": sysUserAccount, "userPassword": "",
				"encoded": client.BuildEncoded(sysUserAccount, password),
				"pwdstr1": "", "pwdstr2": "",
			}, nil)
		if err != nil {
			return nil, fmt.Errorf("重试登录失败: %w", err)
		}
	}

	// 验证登录结果
	bodyStr := string(loginBody)
	if strings.Contains(bodyStr, "<title>登录</title>") && !strings.Contains(bodyStr, "xsMain.jsp") {
		return nil, errors.New("教务系统登录失败，请检查密码")
	}

	// 获取登录后的 session
	postAuthCookies := s.vpnCasService.SyncCookies(ctx, vpnUser, vpnPass, vpnCookies, "jwxt.ahut.edu.cn", "http", "/")

	return mergeCookieMaps(vpnCookies, preAuthCookies, postAuthCookies), nil
}

// ---------- 会话管理 ----------

func (s JwxtService) loadCookies(ctx context.Context, sysUserAccount string) map[string]string {
	cred, err := extSysUserCache.Get(ctx, sysUserAccount, extSysUserCache.JwxtSysCode)
	if err != nil || cred == nil || cred.Token == "" {
		return nil
	}
	var cookies map[string]string
	if err := json.Unmarshal([]byte(cred.Token), &cookies); err == nil {
		return cookies
	}
	return map[string]string{"JSESSIONID": cred.Token}
}

func (s JwxtService) storeCookies(ctx context.Context, sysUserAccount string, cookies map[string]string) error {
	data, err := json.Marshal(cookies)
	if err != nil {
		return err
	}
	return extSysUserCache.Set(ctx, sysUserAccount, extSysUserCache.JwxtSysCode, string(data))
}

func (s JwxtService) updateSession(ctx context.Context, sysUserAccount, sessionID string) error {
	cookies := s.loadCookies(ctx, sysUserAccount)
	if cookies == nil {
		cookies = map[string]string{}
	}
	cookies["JSESSIONID"] = sessionID
	return s.storeCookies(ctx, sysUserAccount, cookies)
}

// ensureSession 确保用户有有效的 session，返回 sessionID 和完整 cookies
func (s JwxtService) ensureSession(ctx context.Context, sysUserAccount, password string, forceRelogin bool) (string, map[string]string, error) {
	v, err, _ := jwxtLoginSingle.Do("jwxt_login:"+sysUserAccount, func() (any, error) {
		cookies := s.loadCookies(ctx, sysUserAccount)
		if !forceRelogin && cookies != nil && cookies["JSESSIONID"] != "" {
			return cookies, nil
		}

		if delErr := extSysUserCache.Delete(ctx, sysUserAccount, extSysUserCache.JwxtSysCode); delErr != nil {
			common.SysError("清除过期凭证失败: " + delErr.Error())
		}

		newCookies, err := s.jwxtClient.JwxtLogin(ctx, sysUserAccount, password)
		if err != nil {
			logger.Push(logDB.LoginLog{
				UserID:     sysUserAccount,
				Username:   sysUserAccount,
				Type:       logDB.LoginTypeJwxt,
				Success:    0,
				FailReason: common.StringPtr(err.Error()),
			})
			return nil, err
		}

		logger.Push(logDB.LoginLog{
			UserID:   sysUserAccount,
			Username: sysUserAccount,
			Type:     logDB.LoginTypeJwxt,
			Success:  1,
		})

		if err := s.storeCookies(ctx, sysUserAccount, newCookies); err != nil {
			common.SysError("存储教务系统凭证失败: " + err.Error())
		}

		cookies = s.loadCookies(ctx, sysUserAccount)
		if cookies == nil || cookies["JSESSIONID"] == "" {
			return nil, errors.New("教务系统登录成功但是无法获取凭证")
		}
		return cookies, nil
	})
	if err != nil {
		return "", nil, err
	}
	cookies := v.(map[string]string)
	return cookies["JSESSIONID"], cookies, nil
}

// JwxtRequest 通用请求（自动 session 管理 + 重试，VPN/直连自适应）
func (s JwxtService) JwxtRequest(ctx context.Context, userID, method, path string, params map[string]string) ([]byte, error) {
	if s.vpnCasService != nil {
		return s.jwxtRequestViaVPN(ctx, userID, method, path, params)
	}
	return s.jwxtRequestDirect(ctx, userID, method, path, params)
}

// JwxtRequestTimeout 使用自定义超时执行教务系统请求，适用于上游响应较慢的场景（如 PDF 下载）。
func (s JwxtService) JwxtRequestTimeout(ctx context.Context, userID, method, path string, params map[string]string, timeout time.Duration) ([]byte, error) {
	if s.vpnCasService != nil {
		return s.jwxtRequestViaVPNTimeout(ctx, userID, method, path, params, timeout)
	}
	return s.jwxtRequestDirectTimeout(ctx, userID, method, path, params, timeout)
}

// jwxtRequestDirect 直连模式请求
func (s JwxtService) jwxtRequestDirect(ctx context.Context, userID, method, path string, params map[string]string) ([]byte, error) {
	sysUserAccount, password, err := s.resolveJwxtCreds(ctx, userID)
	if err != nil {
		return nil, err
	}

	sessionID, cookies, err := s.ensureSession(ctx, sysUserAccount, password, false)
	if err != nil {
		return nil, err
	}

	body, newSessionID, err := s.jwxtClient.DoRequest(ctx, cookies, method, path, params)
	if err != nil {
		return nil, err
	}

	maxRetries := 5
	for i := 0; i < maxRetries && clientIsSessionExpired(body); i++ {
		sessionID, cookies, err = s.ensureSession(ctx, sysUserAccount, password, true)
		if err != nil {
			return nil, err
		}
		body, newSessionID, err = s.jwxtClient.DoRequest(ctx, cookies, method, path, params)
		if err != nil {
			return nil, err
		}
	}

	if clientIsSessionExpired(body) {
		return nil, errors.New("登录凭证异常，请重新绑定教务系统")
	}

	if newSessionID != "" && newSessionID != sessionID {
		if err := s.updateSession(ctx, sysUserAccount, newSessionID); err != nil {
			common.SysError("更新教务系统 session 失败: " + err.Error())
		}
	}

	return body, nil
}

// jwxtRequestDirectTimeout 直连模式请求（自定义超时），适用于上游响应较慢的场景。
func (s JwxtService) jwxtRequestDirectTimeout(ctx context.Context, userID, method, path string, params map[string]string, timeout time.Duration) ([]byte, error) {
	sysUserAccount, password, err := s.resolveJwxtCreds(ctx, userID)
	if err != nil {
		return nil, err
	}

	sessionID, cookies, err := s.ensureSession(ctx, sysUserAccount, password, false)
	if err != nil {
		return nil, err
	}

	body, newSessionID, err := s.jwxtClient.DoRequestTimeout(ctx, cookies, method, path, params, timeout)
	if err != nil {
		return nil, err
	}

	maxRetries := 5
	for i := 0; i < maxRetries && clientIsSessionExpired(body); i++ {
		sessionID, cookies, err = s.ensureSession(ctx, sysUserAccount, password, true)
		if err != nil {
			return nil, err
		}
		body, newSessionID, err = s.jwxtClient.DoRequestTimeout(ctx, cookies, method, path, params, timeout)
		if err != nil {
			return nil, err
		}
	}

	if clientIsSessionExpired(body) {
		return nil, errors.New("登录凭证异常，请重新绑定教务系统")
	}

	if newSessionID != "" && newSessionID != sessionID {
		if err := s.updateSession(ctx, sysUserAccount, newSessionID); err != nil {
			common.SysError("更新教务系统 session 失败: " + err.Error())
		}
	}

	return body, nil
}

// jwxtRequestViaVPN 通过 VPN 代理请求教务系统
// 使用 EnsureSession + 直接 ProxyRequest，跳过每次请求的 cookie 同步以降低延迟、避免高并发阻塞
func (s JwxtService) jwxtRequestViaVPN(ctx context.Context, userID, method, path string, params map[string]string) ([]byte, error) {
	sysUserAccount, password, err := s.resolveJwxtCreds(ctx, userID)
	if err != nil {
		return nil, err
	}
	vpnUser, vpnPass, err := s.resolveVPNCreds(ctx, sysUserAccount)
	if err != nil {
		return nil, err
	}

	vpnClient := s.vpnCasService.Client()

	for i := 0; i < 5; i++ {
		// singleflight 保护的 VPN 会话确保（不包含 cookie 同步）
		vpnCookies, err := s.vpnCasService.EnsureSession(ctx, vpnUser, vpnPass)
		if err != nil {
			return nil, err
		}

		vpnURL := buildJwxtVPNURL(path, params)
		body, err := vpnClient.ProxyRequest(ctx, method, vpnURL, vpnCookies, nil, nil)
		if err != nil {
			return nil, err
		}

		// VPN 登录页 → 会话过期，清除后重试
		if client.IsVpnLoginPage(body) {
			_ = extSysUserCache.Delete(ctx, vpnUser, extSysUserCache.VpnCasSysCode)
			continue
		}

		if !clientIsSessionExpired(body) {
			return body, nil
		}

		// jwxt session 过期，通过 VPN 重新登录教务系统
		if _, err := s.jwxtLoginViaVPN(ctx, sysUserAccount, password); err != nil {
			return nil, err
		}
	}
	return nil, errors.New("登录凭证异常，请重新绑定教务系统")
}

// jwxtRequestViaVPNTimeout 通过 VPN 代理请求教务系统（自定义超时），适用于上游响应较慢的场景。
func (s JwxtService) jwxtRequestViaVPNTimeout(ctx context.Context, userID, method, path string, params map[string]string, timeout time.Duration) ([]byte, error) {
	sysUserAccount, password, err := s.resolveJwxtCreds(ctx, userID)
	if err != nil {
		return nil, err
	}
	vpnUser, vpnPass, err := s.resolveVPNCreds(ctx, sysUserAccount)
	if err != nil {
		return nil, err
	}

	vpnClient := s.vpnCasService.Client()

	for i := 0; i < 5; i++ {
		vpnCookies, err := s.vpnCasService.EnsureSession(ctx, vpnUser, vpnPass)
		if err != nil {
			return nil, err
		}

		vpnURL := buildJwxtVPNURL(path, params)
		body, err := vpnClient.ProxyRequestTimeout(ctx, method, vpnURL, vpnCookies, nil, nil, timeout)
		if err != nil {
			return nil, err
		}

		if client.IsVpnLoginPage(body) {
			_ = extSysUserCache.Delete(ctx, vpnUser, extSysUserCache.VpnCasSysCode)
			continue
		}

		if !clientIsSessionExpired(body) {
			return body, nil
		}

		if _, err := s.jwxtLoginViaVPN(ctx, sysUserAccount, password); err != nil {
			return nil, err
		}
	}
	return nil, errors.New("登录凭证异常，请重新绑定教务系统")
}

// clientIsSessionExpired 检查 jwxt 响应是否表示 session 过期
func clientIsSessionExpired(body []byte) bool {
	s := string(body)
	return strings.Contains(s, "<title>登录</title>") ||
		strings.Contains(s, "LoginToXk") ||
		strings.Contains(s, "请先登录系统")
}

// ---------- BindJwxt ----------

// BindJwxt 绑定教务系统
func (s JwxtService) BindJwxt(ctx context.Context, userID, sysUserAccount, password string) (*types.JwxtBindResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("请求已取消: %w", err)
	}

	var cookies map[string]string
	var loginErr error

	if s.vpnCasService != nil {
		cookies, loginErr = s.jwxtLoginViaVPN(ctx, sysUserAccount, password)
	} else {
		cookies, loginErr = s.jwxtClient.JwxtLogin(ctx, sysUserAccount, password)
	}
	if loginErr != nil {
		return nil, fmt.Errorf("登录失败: %w", loginErr)
	}

	// 保存 session 到 Redis
	if err := s.storeCookies(ctx, sysUserAccount, cookies); err != nil {
		return nil, fmt.Errorf("存储凭证失败: %w", err)
	}

	encryptedPwd, err := encryptSysPassword(password)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}
	if err := extSysUserDB.UpsertSysUser(ctx, userID, extSysUserCache.JwxtSysCode, sysUserAccount, encryptedPwd); err != nil {
		return nil, fmt.Errorf("保存绑定信息失败: %w", err)
	}

	return &types.JwxtBindResponse{
		SysCode:  extSysUserCache.JwxtSysCode,
		Username: sysUserAccount,
		Message:  "登录成功",
		BindTime: time.Now().Unix(),
	}, nil
}

// ---------- 业务查询方法 ----------

// GetJwxtGrades 查询成绩
func (s JwxtService) GetJwxtGrades(ctx context.Context, userID string, params types.JwxtGradeQueryRequest) (string, error) {
	body, err := s.JwxtRequest(ctx, userID, "GET", "/kscj/cjcx_list", map[string]string{
		"kksj": params.Semester,
		"kcxz": params.Type,
		"kcmc": params.Course,
	})
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// buildPlanScoreMap 从培养方案缓存（或拉取）构建课程名→分数映射
// 使用 Background context 避免 HTTP 请求取消影响后台富集
func (s JwxtService) buildPlanScoreMap(ctx context.Context, userID string) map[string]string {
	cacheKey := storageRedis.CacheKeyJwxtTrainingPlan(userID)
	var items []types.JwxtTrainingPlanItem
	if storageRedis.CacheGetJSON(ctx, cacheKey, &items) {
		goto build
	}
	// 缓存未命中，用 Background context 拉取（防 HTTP 断开导致取消）
	items, _ = s.GetJwxtTrainingPlan(context.Background(), userID, types.JwxtTrainingPlanFilter{})
build:
	m := make(map[string]string, len(items))
	for _, item := range items {
		if !strings.HasPrefix(item.Completion, "已修(") || !strings.HasSuffix(item.Completion, ")") {
			continue
		}
		score := strings.TrimSuffix(strings.TrimPrefix(item.Completion, "已修("), ")")
		if score != "" {
			m[item.CourseName] = score
		}
	}
	return m
}

// GetJwxtGradesWithPlan 查询成绩，空分数用培养方案数据交叉填充
func (s JwxtService) GetJwxtGradesWithPlan(ctx context.Context, userID string, params types.JwxtGradeQueryRequest) ([]types.JwxtGradeResponse, error) {
	html, err := s.GetJwxtGrades(ctx, userID, params)
	if err != nil {
		return nil, err
	}

	grades, err := common.ParserJwxtGrades(html)
	if err != nil {
		return nil, err
	}

	// 检查是否有空分数需要填充
	needsEnrich := false
	for i := range grades {
		if grades[i].Score == "" {
			needsEnrich = true
			break
		}
	}
	if !needsEnrich {
		return grades, nil
	}

	planScores := s.buildPlanScoreMap(ctx, userID)
	if len(planScores) == 0 {
		return grades, nil
	}

	for i := range grades {
		if grades[i].Score == "" {
			if s, ok := planScores[grades[i].CourseName]; ok {
				grades[i].Score = s
			}
		}
	}
	return grades, nil
}

// GetJwxtTextbooks 查询教材（缓存 6 小时 + 随机偏移）
func (s JwxtService) GetJwxtTextbooks(ctx context.Context, userID string, params types.JwxtTextbookRequest) ([]types.JwxtTextbookItem, error) {
	cacheKey := storageRedis.CacheKeyJwxtTextbook(userID, params.Xnxqid)
	var cached []types.JwxtTextbookItem
	if storageRedis.CacheGetJSON(ctx, cacheKey, &cached) {
		return cached, nil
	}

	body, err := s.JwxtRequest(ctx, userID, "POST", "/nxsjc/xsjcqr", map[string]string{
		"xnxqid": params.Xnxqid,
	})
	if err != nil {
		return nil, fmt.Errorf("查询教材失败: %w", err)
	}

	items := common.ParseJwxtTextbooks(string(body))
	if items == nil {
		return nil, errors.New("解析教材数据失败")
	}

	storageRedis.CacheSetJSON(ctx, cacheKey, items, 6*time.Hour+storageRedis.AddRandomTimeShift(-1*time.Hour, 1*time.Hour))
	return items, nil
}

// GetJwxtGradeDetail 查询成绩明细
func (s JwxtService) GetJwxtGradeDetail(userID string, params types.JwxtGradeDetailRequest) (*types.JwxtGradeDetailResponse, error) {
	body, err := s.JwxtRequest(context.Background(), userID, "GET", "/kscj/pscj_list.do", map[string]string{
		"jx0404id": params.Jx0404id,
		"cj0708id": params.Cj0708id,
		"zcj":      params.Zcj,
	})
	if err != nil {
		return nil, fmt.Errorf("查询成绩明细失败: %w", err)
	}

	detail, err := common.ParserJwxtGradeDetail(string(body))
	if err != nil {
		return nil, fmt.Errorf("解析成绩明细失败: %w", err)
	}
	return detail, nil
}

// GetJwxtExamSchedule 查询考试安排（缓存 3 小时左右）
func (s JwxtService) GetJwxtExamSchedule(ctx context.Context, userID string, params types.JwxtExamScheduleRequest) ([]types.JwxtExamScheduleResponse, error) {
	cacheKey := storageRedis.CacheKeyJwxtExam(userID, params.Semester)
	var cached []types.JwxtExamScheduleResponse
	if err := storageRedis.GetJSON(ctx, cacheKey, &cached); err == nil && cached != nil {
		return cached, nil
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	type examResp struct {
		body []byte
		err  error
	}
	chC := make(chan examResp, 1)
	chD := make(chan examResp, 1)
	common.Go(func() {
		body, err := s.JwxtRequest(ctx, userID, "GET", "/xsks/xsksap_list", map[string]string{"xnxqid": params.Semester})
		select {
		case chC <- examResp{body, err}:
		case <-ctx.Done():
		}
	})
	common.Go(func() {
		body, err := s.JwxtRequest(ctx, userID, "GET", "/xsks/xsstk_list", map[string]string{"xnxqid": params.Semester})
		select {
		case chD <- examResp{body, err}:
		case <-ctx.Done():
		}
	})

	rC := <-chC
	if rC.err != nil {
		cancel()
		return nil, rC.err
	}
	rD := <-chD
	if rD.err != nil {
		cancel()
		return nil, rD.err
	}

	allList := append(common.ParseExamSchedule(string(rC.body), common.CExamSchedule), common.ParseExamSchedule(string(rD.body), common.DExamSchedule)...)

	sort.Slice(allList, func(i, j int) bool {
		tI, errI := parseExamTime(allList[i].ExamTime)
		tJ, errJ := parseExamTime(allList[j].ExamTime)
		if errI != nil || errJ != nil {
			return errI == nil && errJ != nil
		}
		return tI.Before(tJ)
	})

	// 过滤今日之前的考试
	today := common.TodayZero()
	filtered := allList[:0]
	for _, e := range allList {
		t, err := parseExamTime(e.ExamTime)
		if err != nil || !t.Before(today) {
			filtered = append(filtered, e)
		}
	}
	allList = filtered

	if err := storageRedis.SetJSON(ctx, cacheKey, allList, 3*time.Hour+storageRedis.AddRandomTimeShift(-30*time.Minute, 30*time.Minute)); err != nil {
		common.SysError("写入考试安排缓存失败: " + err.Error())
	}

	return allList, nil
}

func parseExamTime(s string) (time.Time, error) {
	if len(s) >= 16 {
		return time.Parse("2006-01-02 15:04", s[:16])
	}
	return time.Time{}, fmt.Errorf("无法解析考试时间: %s", s)
}

// ---------- 课表查询 ----------

// GetJwxtTrainingPlan 查询培养方案，支持缓存和筛选
// 返回全量筛选后的数据，分页由 caller 处理
func (s JwxtService) GetJwxtTrainingPlan(ctx context.Context, userID string, filter types.JwxtTrainingPlanFilter) ([]types.JwxtTrainingPlanItem, error) {
	// 1. 尝试读缓存
	cacheKey := storageRedis.CacheKeyJwxtTrainingPlan(userID)
	var allItems []types.JwxtTrainingPlanItem
	if storageRedis.CacheGetJSON(ctx, cacheKey, &allItems) {
		// 缓存命中，直接筛选
		return filterItems(allItems, filter), nil
	}

	// 2. 缓存未命中，从教务系统抓取
	body, err := s.JwxtRequest(ctx, userID, "GET", "/pyfa/topyfamx", nil)
	if err != nil {
		return nil, err
	}

	allItems, err = common.ParserTrainingPlan(string(body))
	if err != nil {
		return nil, fmt.Errorf("解析培养方案失败: %w", err)
	}

	// 3. 写入缓存（24h + 随机偏移防雪崩）
	storageRedis.CacheSetJSON(ctx, cacheKey, allItems, 8*time.Hour+storageRedis.AddRandomTimeShift(-2*time.Hour, 2*time.Hour))

	return filterItems(allItems, filter), nil
}

// filterItems 通用筛选逻辑
func filterItems(items []types.JwxtTrainingPlanItem, filter types.JwxtTrainingPlanFilter) []types.JwxtTrainingPlanItem {
	if filter.CourseSystem == "" && filter.CourseAttr == "" && filter.CourseName == "" && filter.Semester == "" {
		return items
	}
	var filtered []types.JwxtTrainingPlanItem
	for _, item := range items {
		if filter.CourseSystem != "" && item.CourseSystem != filter.CourseSystem {
			continue
		}
		if filter.CourseAttr != "" && item.CourseAttr != filter.CourseAttr {
			continue
		}
		if filter.CourseName != "" && !strings.Contains(strings.ToLower(item.CourseName), strings.ToLower(filter.CourseName)) {
			continue
		}
		if filter.Semester != "" && item.Semester != filter.Semester {
			continue
		}
		filtered = append(filtered, item)
	}
	return filtered
}

// GetJwxtClassSchedule 查询课程表（整学期）
func (s JwxtService) GetJwxtClassSchedule(userID string, params types.JwxtClassScheduleRequest) (string, error) {
	body, err := s.JwxtRequest(context.Background(), userID, "GET", "xskb/xskb_list.do", map[string]string{"xnxq01id": params.Semester})
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// GetJwxtWeeklySchedule 按日期查询周课表（缓存 3 天左右）
func (s JwxtService) GetJwxtWeeklySchedule(ctx context.Context, userID string, params types.JwxtWeeklyScheduleRequest) ([]types.JwxtCourseItem, error) {
	cacheKey := storageRedis.CacheKeyJwxtWeekly(userID, params.Rq)
	var cached []types.JwxtCourseItem
	if err := storageRedis.GetJSON(ctx, cacheKey, &cached); err == nil && cached != nil {
		return cached, nil
	}

	body, err := s.JwxtRequest(ctx, userID, "POST", "/framework/main_index_loadkb.jsp", map[string]string{"rq": params.Rq})
	if err != nil {
		return nil, err
	}

	courses := common.ParseJwxtWeeklySchedule(string(body))
	if err := storageRedis.SetJSON(ctx, cacheKey, courses, 72*time.Hour+storageRedis.AddRandomTimeShift(-4*time.Hour, 4*time.Hour)); err != nil {
		common.SysError("写入周课表缓存失败: " + err.Error())
	}
	return courses, nil
}

// GetJwxtDailySchedule 按日期查询当日课表（缓存 3 小时）
func (s JwxtService) GetJwxtDailySchedule(ctx context.Context, userID string, params types.JwxtWeeklyScheduleRequest) ([]types.JwxtCourseItem, error) {
	cacheKey := storageRedis.CacheKeyJwxtDaily(userID, params.Rq)
	var cached []types.JwxtCourseItem
	if err := storageRedis.GetJSON(ctx, cacheKey, &cached); err == nil && cached != nil {
		return cached, nil
	}

	courses, err := s.GetJwxtWeeklySchedule(ctx, userID, params)
	if err != nil {
		return nil, err
	}

	var dayOfWeek int
	if params.Rq != "" {
		t, err := time.Parse("2006-01-02", params.Rq)
		if err == nil {
			dayOfWeek = int(t.Weekday())
			if dayOfWeek == 0 {
				dayOfWeek = 7
			}
		}
	}
	if dayOfWeek == 0 {
		return nil, fmt.Errorf("无效日期: %s", params.Rq)
	}

	var daily []types.JwxtCourseItem
	for _, c := range courses {
		if c.DayOfWeek == dayOfWeek {
			daily = append(daily, c)
		}
	}

	if err := storageRedis.SetJSON(ctx, cacheKey, daily, 3*time.Hour+storageRedis.AddRandomTimeShift(-30*time.Minute, 30*time.Minute)); err != nil {
		common.SysError("写入当日课表缓存失败: " + err.Error())
	}
	return daily, nil
}

// GetJwxtRankingProof 查询成绩排名证明（PDF 解析为结构化 JSON，缓存 4 小时）。
// 路由: /dzqd/cjpmzmdy.do?dyz=0
func (s JwxtService) GetJwxtRankingProof(ctx context.Context, userID string, dyz string) (*types.JwxtRankingProofResponse, error) {
	cacheKey := storageRedis.CacheKeyJwxtRankingProof(userID)
	var cached types.JwxtRankingProofResponse
	if storageRedis.CacheGetJSON(ctx, cacheKey, &cached) {
		return &cached, nil
	}

	body, err := s.JwxtRequestTimeout(ctx, userID, "GET", "dzqd/cjpmzmdy.do", map[string]string{"dyz": dyz}, 60*time.Second)
	if err != nil {
		return nil, fmt.Errorf("查询排名证明失败: %w", err)
	}

	text, err := common.ExtractPDFText(body)
	if err != nil {
		return nil, fmt.Errorf("PDF 文本提取失败: %w", err)
	}

	result, err := common.ParseRankingProof(text)
	if err != nil {
		return nil, fmt.Errorf("排名数据解析失败: %w", err)
	}

	storageRedis.CacheSetJSON(ctx, cacheKey, result, 4*time.Hour+storageRedis.AddRandomTimeShift(-1*time.Hour, 1*time.Hour))
	return result, nil
}
