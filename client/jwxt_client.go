package client

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/dao"
	"github.com/domye/campus/model"
	"github.com/go-resty/resty/v2"
	"golang.org/x/net/publicsuffix"
)

// Jwxt 教务系统客户端
var Jwxt *resty.Client

// InitJwxtClient 初始化教务系统客户端
func InitJwxtClient() {
	// 创建 cookie jar 用于管理会话
	jar, _ := cookiejar.New(&cookiejar.Options{
		PublicSuffixList: publicsuffix.List,
	})

	Jwxt = resty.New().
		SetBaseURL(common.JwxtBaseURL).
		SetTimeout(15 * time.Second).
		SetRetryCount(2).
		SetRetryWaitTime(500 * time.Millisecond).
		SetCookieJar(jar).
		SetHeaders(map[string]string{
			"User-Agent":   common.UA,
			"Content-Type": "application/x-www-form-urlencoded",
		}).
		SetTransport(&http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 20,
			IdleConnTimeout:     90 * time.Second,
		})

	// 设置代理（调试用）
	Jwxt.SetProxy("http://127.0.0.1:9000")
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

	resp, err := Jwxt.R().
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

	// 从 cookie jar 提取 JSESSIONID（登录通过重定向设置 cookie）
	sessionID := extractJSESSIONID()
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

// extractJSESSIONIDFromJar 从 cookie jar 中提取 JSESSIONID
func extractJSESSIONID() string {
	jar := Jwxt.GetClient().Jar
	if jar == nil {
		return ""
	}
	u, _ := url.Parse(common.JwxtBaseURL)
	for _, cookie := range jar.Cookies(u) {
		if cookie.Name == "JSESSIONID" {
			return cookie.Value
		}
	}
	return ""
}

// updateSession 更新用户 session
func updateSession(username, sessionID string) error {
	return common.SetSysCredential(username, common.JwxtSysCode, sessionID)
}

// ensureSession 确保用户有有效的 session，返回用户信息和 sessionID
func ensureSession(userID string) (*model.SysUser, string, error) {
	sysUser, err := dao.GetSysUserByUserID(userID, common.JwxtSysCode)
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
func isSessionExpired(statusCode int, body []byte) bool {
	return statusCode == 302 || (statusCode == 200 && strings.Contains(string(body), "LoginToXk"))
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

	// session 过期，重新登录后重试
	if isSessionExpired(200, body) {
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

	// 更新 session
	if newCookie != nil && newCookie.Value != sessionID {
		updateSession(sysUser.Username, newCookie.Value)
	}

	return body, nil
}

// JwxtLogout 教务系统登出
func JwxtLogout(userID string) error {
	// 检查是否已绑定
	_, err := dao.GetSysUserByUserID(userID, common.JwxtSysCode)
	if err != nil {
		return errors.New("未绑定教务系统")
	}

	// 发送登出请求
	_, err = Jwxt.R().Get("/logout")

	return err
}

// GradeQueryParams 成绩查询参数
type GradeQueryParams struct {
	Kksj  string `json:"kksj"`  // 开课学期
	Kcxz  string `json:"kcxz"`  // 课程性质
	Kcmc  string `json:"kcmc"`  // 课程名称
}

// ToQueryParams 转换为请求参数
func (p *GradeQueryParams) ToQueryParams() map[string]string {
	params := make(map[string]string)
	if p.Kksj != "" {
		params["kksj"] = p.Kksj
	}
	if p.Kcxz != "" {
		params["kcxz"] = p.Kcxz
	}
	if p.Kcmc != "" {
		params["kcmc"] = p.Kcmc
	}
	return params
}

// GetJwxtGrades 查询成绩
func GetJwxtGrades(userID string, params *GradeQueryParams) (string, error) {
	body, err := JwxtRequest(userID, "GET", "/kscj/cjcx_list", params.ToQueryParams(), nil)
	if err != nil {
		return "", err
	}

	return string(body), nil
}
