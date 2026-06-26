package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	"github.com/domye/campus/logger"
	"github.com/domye/campus/model"
	"github.com/domye/campus/types"

	"github.com/domye/campus/common"
	"github.com/go-resty/resty/v2"
	"golang.org/x/net/publicsuffix"
	"golang.org/x/sync/singleflight"
)

// JwxtClient 教务系统客户端
type JwxtClient struct {
	http_client *resty.Client
	transport   *http.Transport // 共享连接池，供登录临时客户端复用
	loginGroup  singleflight.Group
}

// NewJwxtClient 初始化教务系统客户端
func NewJwxtClient(transport *http.Transport) JwxtClient {
	http_client := resty.New().
		SetBaseURL(common.JwxtBaseURL).
		SetTimeout(15 * time.Second).
		SetRetryCount(2).
		SetRetryWaitTime(500 * time.Millisecond).
		SetHeaders(map[string]string{
			"User-Agent":   common.UA,
			"Content-Type": "application/x-www-form-urlencoded",
		}).
		SetTransport(transport)

	common.SetProxyFromEnv(http_client)

	return JwxtClient{
		http_client: http_client,
		transport:   transport,
	}
}

// BuildEncoded 构建登录凭证
func BuildEncoded(username, password string) string {
	return common.Base64Encode(username) + "%%%" + common.Base64Encode(password)
}

// JwxtLogin 教务系统登录

// 重试直到获取有效 session
// 会将登陆获取的cookies存进redis
func (c *JwxtClient) JwxtLogin(username, password string) error {
	encoded := BuildEncoded(username, password)

	formData := url.Values{}
	formData.Set("userAccount", username)
	formData.Set("userPassword", "")
	formData.Set("encoded", encoded)
	formData.Set("pwdstr1", "")
	formData.Set("pwdstr2", "")

	// 创建临时客户端用于登录，使用独立的 cookie jar 避免多用户 session 污染
	// 同时复用共享的 transport，减少 TCP 连接建立次数
	jar, _ := cookiejar.New(&cookiejar.Options{
		PublicSuffixList: publicsuffix.List,
	})
	loginClient := resty.New().
		SetBaseURL(common.JwxtBaseURL).
		SetTimeout(15 * time.Second).
		SetCookieJar(jar).
		SetTransport(c.transport). // 复用共享连接池
		SetHeaders(map[string]string{
			"User-Agent":   common.UA,
			"Content-Type": "application/x-www-form-urlencoded",
		})
	common.SetProxyFromEnv(loginClient)

	// 重试登录直到返回有效 session（最多 5 次，间隔 1 秒）
	var sessionID string
	const maxRetries = 2
	for i := range maxRetries {
		resp, err := loginClient.R().
			SetHeader("Content-Type", "application/x-www-form-urlencoded").
			SetBody(formData.Encode()).
			Post(common.JwxtLoginURL)
		if err != nil {
			return fmt.Errorf("登录请求失败: %w", err)
		}

		// 检查响应体是否为登录页（登录页 HTML 而非重定向）
		bodyStr := string(resp.Body())
		if strings.Contains(bodyStr, "<title>登录</title>") {
			if i < maxRetries-1 {
				time.Sleep(time.Second)
				continue
			}
			return errors.New("多次登录失败，请稍后重试")
		}

		// 检查最终 URL 是否为主页（登录成功会重定向到主页）
		if strings.Contains(resp.RawResponse.Request.URL.String(), "xsMain.jsp") {
			u, _ := url.Parse(common.JwxtBaseURL)
			for _, cookie := range jar.Cookies(u) {
				if cookie.Name == "JSESSIONID" {
					sessionID = cookie.Value
					break
				}
			}
			if sessionID != "" {
				break
			}
		}

		// 既不是重定向到 xsMain.jsp，也不是登录页 — 异常状态
		if i == 0 {
			return fmt.Errorf("登录异常，状态码: %d", resp.StatusCode())
		}
	}

	if sessionID == "" {
		return errors.New("登录成功但未获取到 session")
	}

	// 提取所有 cookie（含 SERVERID_jwxt 等负载均衡亲和性 cookie）存储为 JSON
	u, _ := url.Parse(common.JwxtBaseURL)
	allCookies := make(map[string]string)
	for _, c := range jar.Cookies(u) {
		allCookies[c.Name] = c.Value
	}
	if err := c.storeCookies(username, allCookies); err != nil {
		return fmt.Errorf("存储凭证失败: %w", err)
	}

	return nil
}

// storeCookies 将 cookie 字典存储到 Redis（JSON 序列化）
func (c *JwxtClient) storeCookies(userID string, cookies map[string]string) error {
	data, err := json.Marshal(cookies)
	if err != nil {
		return err
	}
	return common.SetSysCredential(context.Background(), userID, common.JwxtSysCode, string(data))
}

// updateSession 更新用户 session（仅更新 JSESSIONID 并重新存储）
func (c *JwxtClient) updateSession(username, sessionID string) error {
	oldCookies := c.loadCookies(username)
	if oldCookies == nil {
		oldCookies = map[string]string{}
	}
	oldCookies["JSESSIONID"] = sessionID
	return c.storeCookies(username, oldCookies)
}

// loadCookies 从 Redis 加载 cookie 字典
func (c *JwxtClient) loadCookies(userID string) map[string]string {
	cred, err := common.GetSysCredential(context.Background(), userID, common.JwxtSysCode)
	if err != nil || cred == nil || cred.Token == "" {
		return nil
	}
	// 尝试解析为 JSON map（新格式）
	var cookies map[string]string
	if err := json.Unmarshal([]byte(cred.Token), &cookies); err == nil {
		return cookies
	}
	// 兼容旧格式：纯 JSESSIONID 字符串
	return map[string]string{"JSESSIONID": cred.Token}
}

// ensureSession 确保用户有有效的 session，返回用户信息、sessionID 和完整 cookies
// 返回 cookies 供上层直接传递给 doJwxtRequest，避免后续重复 loadCookies
// forceRelogin=true 时跳过 Redis 缓存，强制重新登录
func (c *JwxtClient) ensureSession(userID string, forceRelogin bool) (*model.SysUser, string, map[string]string, error) {
	sysUser, err := model.GetSysUserByUserID(context.Background(), userID, common.JwxtSysCode)
	if err != nil {
		return nil, "", nil, errors.New("未绑定教务系统")
	}

	// 解密密码
	plainPwd, err := decryptSysPassword(sysUser.Password)
	if err != nil {
		return nil, "", nil, fmt.Errorf("密码解密失败: %w", err)
	}
	cookies, err := c.refreshSessionSignleFlight(userID, sysUser.Username, plainPwd, forceRelogin)
	if err != nil {
		return nil, "", nil, err
	}

	return sysUser, cookies["JSESSIONID"], cookies, nil
}

// refreshSessionSignleFlight 同一时间仅能一次向学校教务系统刷新凭证
func (c *JwxtClient) refreshSessionSignleFlight(userID string, username string, password string, forceRelogin bool) (map[string]string, error) {
	v, err, shared := c.loginGroup.Do("jwxt_login:"+userID, func() (any, error) {
		cookies := c.loadCookies(username)
		if !forceRelogin && cookies != nil && cookies["JSESSIONID"] != "" {
			return cookies, nil
		}

		// 在 singleflight 保护下删除过期/无效凭证，避免其他 goroutine 在
		// storeCookies 和 loadCookies 之间插入 DeleteSysCredential 导致竞态
		if delErr := common.DeleteSysCredential(context.Background(), username, common.JwxtSysCode); delErr != nil {
			common.SysError("清除过期凭证失败: " + delErr.Error())
		}

		if err := c.JwxtLogin(username, password); err != nil {
			logger.Push(model.LoginLog{
				UserID:     userID,
				Username:   username,
				Type:       model.LoginTypeJwxt,
				Success:    0,
				FailReason: common.StringPtr(err.Error()),
			})
			return nil, err
		}

		logger.Push(model.LoginLog{
			UserID:   userID,
			Username: username,
			Type:     model.LoginTypeJwxt,
			Success:  1,
		})

		cookies = c.loadCookies(username)
		if cookies == nil || cookies["JSESSIONID"] == "" {
			return nil, errors.New("教务系统登录成功但是无法获取凭证")
		}
		return cookies, nil
	})

	_ = shared // 或许可以拿来做日志，但是现在先置空
	if err != nil {
		return nil, err
	}
	return v.(map[string]string), nil
}

// doJwxtRequest 执行请求，携带传入的 cookies（由 ensureSession 提供），避免重复 Redis 读取
func (c *JwxtClient) doJwxtRequest(sessionID string, cookies map[string]string, method, path string, params map[string]string) ([]byte, *http.Cookie, error) {
	req := c.http_client.R()
	for name, value := range cookies {
		req.SetCookie(&http.Cookie{Name: name, Value: value})
	}
	// 确保使用最新的 JSESSIONID
	req.SetCookie(&http.Cookie{Name: "JSESSIONID", Value: sessionID})

	if params != nil {
		req.SetQueryParams(params)
	}

	var resp *resty.Response
	var err error
	switch strings.ToUpper(method) {
	case "GET":
		resp, err = req.Get(path)
	case "POST":
		resp, err = req.Post(path)
	default:
		return nil, nil, fmt.Errorf("不支持的请求方法: %s", method)
	}
	if err != nil {
		return nil, nil, err
	}

	for _, cookie := range resp.Cookies() {
		if cookie.Name == "JSESSIONID" {
			return resp.Body(), cookie, nil
		}
	}
	return resp.Body(), nil, nil
}

// isSessionExpired 检查响应是否表示 session 过期
func isSessionExpired(body []byte) bool {
	// 方式1：登录页标题特征（最稳定）
	if strings.Contains(string(body), "<title>登录</title>") {
		return true
	}
	// 方式2：强智教务登录页表单 action 特征
	if strings.Contains(string(body), "LoginToXk") {
		return true
	}
	// 方式3：其他常见登录页特征
	if strings.Contains(string(body), "请先登录系统") {
		return true
	}
	return false
}

// JwxtRequest 通用请求（自动处理 session）
func (c *JwxtClient) JwxtRequest(userID, method, path string, params map[string]string, result any) ([]byte, error) {
	sysUser, sessionID, cookies, err := c.ensureSession(userID, false)
	if err != nil {
		return nil, err
	}

	body, newCookie, err := c.doJwxtRequest(sessionID, cookies, method, path, params)
	if err != nil {
		return nil, err
	}

	// session 过期重试（最多 5 次）
	// 不再手动删除 Redis 凭证，由 ensureSession → refreshSessionSignleFlight
	// 在 singleflight 保护下统一处理删除 + 重新登录，避免并发竞态
	maxRetries := 5
	for i := 0; i < maxRetries && isSessionExpired(body); i++ {
		var s *model.SysUser
		s, sessionID, cookies, err = c.ensureSession(userID, true)
		if err != nil {
			return nil, err
		}
		sysUser = s
		body, newCookie, err = c.doJwxtRequest(sessionID, cookies, method, path, params)
		if err != nil {
			return nil, err
		}
	}

	if isSessionExpired(body) {
		return nil, errors.New("登录凭证异常，请重新绑定教务系统")
	}

	// 更新 session（失败不应影响当前请求，但记录错误）
	if newCookie != nil && newCookie.Value != sessionID {
		if err := c.updateSession(sysUser.Username, newCookie.Value); err != nil {
			common.SysError("更新教务系统 session 失败: " + err.Error())
		}
	}

	return body, nil
}

// JwxtLogout 教务系统登出
func (c *JwxtClient) JwxtLogout(userID string) error {
	sysUser, sessionID, cookies, err := c.ensureSession(userID, false)
	if err != nil {
		return errors.New("未绑定教务系统")
	}

	// 使用 ensureSession 返回的 cookies，避免重复 loadCookies
	req := c.http_client.R()
	for name, value := range cookies {
		req.SetCookie(&http.Cookie{Name: name, Value: value})
	}
	req.SetCookie(&http.Cookie{Name: "JSESSIONID", Value: sessionID})

	_, err = req.Get("/logout")

	// 登出后清除 Redis 中的凭证
	if delErr := common.DeleteSysCredential(context.Background(), sysUser.Username, common.JwxtSysCode); delErr != nil {
		common.SysError("清除教务系统凭证失败: " + delErr.Error())
	}
	return err
}

// GetJwxtGrades 查询成绩
func (c *JwxtClient) GetJwxtGrades(userID string, request types.JwxtGradeQueryRequest) (string, error) {
	body, err := c.JwxtRequest(userID, "GET", "/kscj/cjcx_list", map[string]string{
		"kksj": request.Semester,
		"kcxz": request.Type,
		"kcmc": request.Course,
	}, nil)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

// GetJwxtGradeDetail 查询成绩明细（平时分、期末成绩等）
// 对应 /kscj/pscj_list.do 接口
func (c *JwxtClient) GetJwxtGradeDetail(userID string, request types.JwxtGradeDetailRequest) (string, error) {
	body, err := c.JwxtRequest(userID, "GET", "/kscj/pscj_list.do", map[string]string{
		"jx0404id": request.Jx0404id,
		"cj0708id": request.Cj0708id,
		"zcj":      request.Zcj,
	}, nil)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

// GetJwxtCExamSchedule 查询C类考试安排
func (c *JwxtClient) GetJwxtCExamSchedule(userID string, request types.JwxtExamScheduleRequest) (string, error) {
	body, err := c.JwxtRequest(userID, "GET", "/xsks/xsksap_list", map[string]string{
		"xnxqid": request.Semester,
	}, nil)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

// GetJwxtDExamSchedule 查询D类考试安排
func (c *JwxtClient) GetJwxtDExamSchedule(userID string, request types.JwxtExamScheduleRequest) (string, error) {
	body, err := c.JwxtRequest(userID, "GET", "/xsks/xsstk_list", map[string]string{
		"xnxqid": request.Semester,
	}, nil)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

// GetJwxtClassSchedule 查询课程表（整学期）
func (c *JwxtClient) GetJwxtClassSchedule(userID string, request types.JwxtClassScheduleRequest) (string, error) {
	body, err := c.JwxtRequest(userID, "GET", "xskb/xskb_list.do", map[string]string{
		"xnxq01id": request.Semester,
	}, nil)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

// GetJwxtWeeklySchedule 按日期查询周课表
func (c *JwxtClient) GetJwxtWeeklySchedule(userID string, request types.JwxtWeeklyScheduleRequest) (string, error) {
	body, err := c.JwxtRequest(userID, "POST", "/framework/main_index_loadkb.jsp", map[string]string{
		"rq": request.Rq,
	}, nil)
	if err != nil {
		return "", err
	}

	return string(body), nil
}
