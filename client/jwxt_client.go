package client

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	"github.com/domye/campus/model"
	"github.com/domye/campus/types"

	"github.com/domye/campus/common"
	"github.com/go-resty/resty/v2"
	"golang.org/x/net/publicsuffix"
)

// Jwxt 教务系统客户端
var Jwxt *resty.Client

// jwxtTransport 共享的连接池，给所有 jwxt 子客户端复用
// 避免每次登录都创建新的 TCP 连接，同时保持 cookie jar 独立防止多用户 cookie 污染
var jwxtTransport = &http.Transport{
	MaxIdleConns:        100,
	MaxIdleConnsPerHost: 20, // 最多 20 个连接到 jwxt.ahut.edu.cn
	IdleConnTimeout:     90 * time.Second,
}

// InitJwxtClient 初始化教务系统客户端
func InitJwxtClient() {
	Jwxt = resty.New().
		SetBaseURL(common.JwxtBaseURL).
		SetTimeout(15 * time.Second).
		SetRetryCount(2).
		SetRetryWaitTime(500 * time.Millisecond).
		SetHeaders(map[string]string{
			"User-Agent":   common.UA,
			"Content-Type": "application/x-www-form-urlencoded",
		}).
		SetTransport(jwxtTransport)

	// 根据环境变量 CLIENT_HTTP_PROXY 设置代理
	if proxyURL := common.GetProxyURL(); proxyURL != "" {
		Jwxt.SetProxy(proxyURL)
	}
}

// BuildEncoded 构建登录凭证
func BuildEncoded(username, password string) string {
	return common.Base64Encode(username) + "%%%" + common.Base64Encode(password)
}

// JwxtLoginResponse 登录响应
type JwxtLoginResponse struct {
	Success  bool
	Username string
	Message  string
}

// JwxtLogin 教务系统登录
func JwxtLogin(username, password string) (*JwxtLoginResponse, error) {
	encoded := BuildEncoded(username, password)

	formData := url.Values{}
	formData.Set("userAccount", username)
	formData.Set("userPassword", "")
	formData.Set("encoded", encoded)
	formData.Set("pwdstr1", "")
	formData.Set("pwdstr2", "")

	// 创建临时客户端用于登录，使用独立的 cookie jar 避免多用户 session 污染
	// 同时复用共享的 jwxtTransport，减少 TCP 连接建立次数
	jar, _ := cookiejar.New(&cookiejar.Options{
		PublicSuffixList: publicsuffix.List,
	})
	loginClient := resty.New().
		SetBaseURL(common.JwxtBaseURL).
		SetTimeout(15 * time.Second).
		SetCookieJar(jar).
		SetTransport(jwxtTransport). // 复用共享连接池
		SetHeaders(map[string]string{
			"User-Agent":   common.UA,
			"Content-Type": "application/x-www-form-urlencoded",
		})
	// 根据环境变量 CLIENT_HTTP_PROXY 设置代理
	if proxyURL := common.GetProxyURL(); proxyURL != "" {
		loginClient.SetProxy(proxyURL)
	}

	resp, err := loginClient.R().
		SetHeader("Content-Type", "application/x-www-form-urlencoded").
		SetBody(formData.Encode()).
		Post(common.JwxtLoginURL)
	if err != nil {
		return nil, fmt.Errorf("登录请求失败: %w", err)
	}

	// 检查最终 URL 是否为主页（登录成功会重定向到主页）
	if !strings.Contains(resp.RawResponse.Request.URL.String(), "xsMain.jsp") {
		if resp.StatusCode() == 200 {
			return nil, errors.New("请检查账号密码")
		}
		return nil, fmt.Errorf("登录失败，状态码: %d", resp.StatusCode())
	}

	// 从临时客户端的 cookie jar 提取 JSESSIONID
	var sessionID string
	u, _ := url.Parse(common.JwxtBaseURL)
	for _, cookie := range jar.Cookies(u) {
		if cookie.Name == "JSESSIONID" {
			sessionID = cookie.Value
			break
		}
	}
	if sessionID == "" {
		return nil, errors.New("登录成功但未获取到 session")
	}
	if err := updateSession(username, sessionID); err != nil {
		return nil, fmt.Errorf("存储凭证失败: %w", err)
	}

	return &JwxtLoginResponse{
		Success:  true,
		Username: username,
		Message:  "登录成功",
	}, nil
}

// updateSession 更新用户 session
func updateSession(username, sessionID string) error {
	return common.SetSysCredential(username, common.JwxtSysCode, sessionID)
}

// ensureSession 确保用户有有效的 session，返回用户信息和 sessionID
func ensureSession(userID string) (*model.SysUser, string, error) {
	sysUser, err := model.GetSysUserByUserID(userID, common.JwxtSysCode)
	if err != nil {
		return nil, "", errors.New("未绑定教务系统")
	}

	cred, err := common.GetSysCredential(sysUser.Username, common.JwxtSysCode)
	if err == nil && cred != nil && cred.Token != "" {
		return sysUser, cred.Token, nil
	}

	// session 不存在，重新登录
	if _, err := JwxtLogin(sysUser.Username, sysUser.Password); err != nil {
		return nil, "", fmt.Errorf("登录失败: %w", err)
	}

	cred, err = common.GetSysCredential(sysUser.Username, common.JwxtSysCode)
	if err != nil || cred == nil || cred.Token == "" {
		return nil, "", errors.New("登录成功但无法获取凭证")
	}
	return sysUser, cred.Token, nil
}

// doJwxtRequest 执行请求，返回响应体和新 cookie
func doJwxtRequest(sessionID, method, path string, params map[string]string) ([]byte, *http.Cookie, error) {
	req := Jwxt.R().SetCookie(&http.Cookie{
		Name:  "JSESSIONID",
		Value: sessionID,
	})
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
func JwxtRequest(userID, method, path string, params map[string]string, result any) ([]byte, error) {
	sysUser, sessionID, err := ensureSession(userID)
	if err != nil {
		return nil, err
	}

	body, newCookie, err := doJwxtRequest(sessionID, method, path, params)
	if err != nil {
		return nil, err
	}

	// session 过期重试：最多重试 2 次，防止远程登录请求堆积
	maxRetries := 3
	for i := 0; i < maxRetries && isSessionExpired(body); i++ {
		if _, err := JwxtLogin(sysUser.Username, sysUser.Password); err != nil {
			return nil, fmt.Errorf("重新登录失败: %w", err)
		}
		_, sessionID, err = ensureSession(userID)
		if err != nil {
			return nil, err
		}
		body, newCookie, err = doJwxtRequest(sessionID, method, path, params)
		if err != nil {
			return nil, err
		}
	}

	if isSessionExpired(body) {
		return nil, errors.New("登录凭证异常，请重新绑定教务系统")
	}

	// 更新 session
	if newCookie != nil && newCookie.Value != sessionID {
		err := updateSession(sysUser.Username, newCookie.Value)
		if err != nil {
			return nil, fmt.Errorf("更新凭证失败: %w", err)
		}
	}

	return body, nil
}

// JwxtLogout 教务系统登出
func JwxtLogout(userID string) error {
	// 检查是否已绑定
	_, err := model.GetSysUserByUserID(userID, common.JwxtSysCode)
	if err != nil {
		return errors.New("未绑定教务系统")
	}

	// 获取用户 session 并携带登出
	sysUser, sessionID, err := ensureSession(userID)
	if err != nil {
		return err
	}

	_, err = Jwxt.R().
		SetCookie(&http.Cookie{Name: "JSESSIONID", Value: sessionID}).
		Get("/logout")

	// 登出后清除 Redis 中的凭证
	_ = common.DeleteSysCredential(sysUser.Username, common.JwxtSysCode)
	return err
}

// GetJwxtGrades 查询成绩
func GetJwxtGrades(userID string, request types.JwxtGradeQueryRequest) (string, error) {
	body, err := JwxtRequest(userID, "GET", "/kscj/cjcx_list", map[string]string{
		"kksj": request.Semester,
		"kcxz": request.Type,
		"kcmc": request.Course,
	}, nil)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

func GetJwxtCExamSchedule(userID string, request types.JwxtExamScheduleRequest) (string, error) {
	body, err := JwxtRequest(userID, "GET", "/xsks/xsksap_list", map[string]string{
		"xnxqid": request.Semester,
	}, nil)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

func GetJwxtDExamSchedule(userID string, request types.JwxtExamScheduleRequest) (string, error) {
	body, err := JwxtRequest(userID, "GET", "/xsks/xsstk_list", map[string]string{
		"xnxqid": request.Semester,
	}, nil)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

func GetJwxtClassSchedule(userID string, request types.JwxtClassScheduleRequest) (string, error) {
	body, err := JwxtRequest(userID, "GET", "xskb/xskb_list.do", map[string]string{
		"xnxq01id": request.Semester,
	}, nil)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

// GetJwxtWeeklySchedule 按日期查询周课表
func GetJwxtWeeklySchedule(userID string, request types.JwxtWeeklyScheduleRequest) (string, error) {
	body, err := JwxtRequest(userID, "POST", "/framework/main_index_loadkb.jsp", map[string]string{
		"rq": request.Rq,
	}, nil)
	if err != nil {
		return "", err
	}

	return string(body), nil
}
