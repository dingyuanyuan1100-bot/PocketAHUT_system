package client

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/domye/campus/pkg/httputil"
	"github.com/go-resty/resty/v2"
)

const (
	chaoxingPassportURL = "https://passport2.chaoxing.com"
	chaoxingMoocURL     = "https://mooc1-1.chaoxing.com"
	chaoxingAPIURL      = "https://mooc1-api.chaoxing.com"
	chaoxingAESKey      = "u2oh6Vu^HWe4_AES" // 16 bytes
	chaoxingLoginMinGap = 50 * time.Millisecond
	chaoxingUA          = "com.chaoxing.mobile/ChaoXingStudy_3_4.7.4_android_phone_593_53 (@Kalimdor)_5c350b7c7b344437b2b448ffe2f45a59"
)

// chaoxingLoginResp 学习通登录 API JSON 响应结构。
type chaoxingLoginResp struct {
	Status bool   `json:"status"`
	Msg2   string `json:"msg2,omitempty"`
	Msg    string `json:"msg,omitempty"`
	URL    string `json:"url,omitempty"`
}

// ChaoxingClient 学习通 HTTP 客户端。
// Login 方法内部有互斥锁限速，其他方法线程安全。
type ChaoxingClient struct {
	apiClient  *resty.Client // mooc1-api / mooc1-1
	loginResty *resty.Client // passport2（无 cookie jar，不跟重定向）
	transport  *http.Transport
	proxyURL   string
	loginMu    sync.Mutex
	lastLoginAt time.Time
}

// NewChaoxingClient 创建学习通客户端。
func NewChaoxingClient(transport *http.Transport, proxyURL string, timeout time.Duration) *ChaoxingClient {
	headers := map[string]string{
		"User-Agent": chaoxingUA,
		"Accept":     "text/html, */*; q=0.01",
	}

	apiClient := resty.New().
		SetTimeout(timeout).
		SetRetryCount(2).
		SetRetryWaitTime(500 * time.Millisecond).
		SetTransport(transport).
		SetHeaders(headers)
	httputil.SetProxyFromEnv(apiClient, proxyURL)

	// 登录客户端：独立，无 cookie jar，手动提取 cookies
	loginResty := resty.New().
		SetTimeout(30 * time.Second).
		SetTransport(transport).
		SetHeaders(map[string]string{
			"User-Agent": chaoxingUA,
		})
	httputil.SetProxyFromEnv(loginResty, proxyURL)
	loginResty.SetRedirectPolicy(resty.NoRedirectPolicy())

	return &ChaoxingClient{
		apiClient:  apiClient,
		loginResty: loginResty,
		transport:  transport,
		proxyURL:   proxyURL,
	}
}

// encryptChaoxing AES-CBC 加密（IV=Key, PKCS7 填充, Base64 输出）。
func encryptChaoxing(raw string) (string, error) {
	key := []byte(chaoxingAESKey)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("创建 AES cipher 失败: %w", err)
	}

	plaintext := pkcs7Pad([]byte(raw), aes.BlockSize)
	ciphertext := make([]byte, len(plaintext))

	mode := cipher.NewCBCEncrypter(block, key) // IV = Key
	mode.CryptBlocks(ciphertext, plaintext)

	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// pkcs7Pad PKCS7 填充。
func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padtext...)
}

// Login 学习通登录，返回 cookies。
func (c *ChaoxingClient) Login(ctx context.Context, username, password string) (map[string]string, error) {
	c.loginMu.Lock()
	defer c.loginMu.Unlock()

	// 登录限速
	if gap := time.Since(c.lastLoginAt); gap < chaoxingLoginMinGap {
		time.Sleep(chaoxingLoginMinGap - gap)
	}
	c.lastLoginAt = time.Now()

	encUname, err := encryptChaoxing(username)
	if err != nil {
		return nil, err
	}
	encPwd, err := encryptChaoxing(password)
	if err != nil {
		return nil, err
	}

	// 使用 resty SetFormData 发送（不设 SetResult，因 Content-Type 为 text/html 导致 resty 跳过 JSON 解析）
	resp, err := c.loginResty.R().
		SetContext(ctx).
		SetHeader("X-Requested-With", "XMLHttpRequest").
		SetFormData(map[string]string{
			"fid":               "0",
			"uname":             encUname,
			"password":          encPwd,
			"refer":             "https://i.chaoxing.com",
			"t":                 "true",
			"forbidotherlogin":  "0",
			"validate":          "",
			"doubleFactorLogin": "0",
			"independentId":     "0",
		}).
		Post(chaoxingPassportURL + "/fanyalogin")

	if err != nil {
		return nil, fmt.Errorf("学习通登录请求失败: %w", err)
	}

	// 手动解析 JSON（因响应 Content-Type 为 text/html 而非 application/json）
	var loginResp chaoxingLoginResp
	if err := json.Unmarshal(resp.Body(), &loginResp); err != nil {
		return nil, fmt.Errorf("解析登录响应失败: %w", err)
	}

	if !loginResp.Status {
		msg := loginResp.Msg2
		if msg == "" {
			msg = loginResp.Msg
		}
		if msg == "" {
			msg = "账号或密码错误"
		}
		return nil, fmt.Errorf("学习通登录失败: %s", msg)
	}

	// 提取 cookies
	cookies := make(map[string]string)
	for _, cookie := range resp.Cookies() {
		cookies[cookie.Name] = cookie.Value
	}

	return cookies, nil
}

// FetchAllCourses 获取课程列表页面原始 HTML。
func (c *ChaoxingClient) FetchAllCourses(ctx context.Context, cookies map[string]string) ([]byte, error) {
	req := c.apiClient.R().
		SetContext(ctx).
		SetHeader("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8").
		SetHeader("X-Requested-With", "XMLHttpRequest").
		SetFormData(map[string]string{
			"courseType":       "1",
			"courseFolderId":   "0",
			"baseEducation":    "0",
			"superstarClass":   "",
			"courseFolderSize": "0",
		})
	httputil.SetCookies(req, cookies)

	resp, err := req.Post(chaoxingMoocURL + "/mooc-ans/visit/courselistdata")
	if err != nil {
		return nil, fmt.Errorf("获取课程列表失败: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("获取课程列表失败, 状态码: %d", resp.StatusCode())
	}

	return resp.Body(), nil
}

// FetchMyWork 获取作业页面原始 HTML（my_work 方案）。
func (c *ChaoxingClient) FetchMyWork(ctx context.Context, cookies map[string]string) ([]byte, error) {
	req := c.apiClient.R().SetContext(ctx)
	httputil.SetCookies(req, cookies)

	resp, err := req.Get(chaoxingAPIURL + "/mooc-ans/work/stu-work")
	if err != nil {
		return nil, fmt.Errorf("获取作业列表失败: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("获取作业列表失败, 状态码: %d", resp.StatusCode())
	}

	return resp.Body(), nil
}

// FetchCourseTasks 获取指定课程的作业列表原始 HTML（task-list 接口）。
func (c *ChaoxingClient) FetchCourseTasks(ctx context.Context, cookies map[string]string, courseID, clazzID, cpi string) ([]byte, error) {
	req := c.apiClient.R().SetContext(ctx)
	httputil.SetCookies(req, cookies)
	req.SetQueryParams(map[string]string{
		"courseId": courseID,
		"classId":  clazzID,
		"cpi":      cpi,
	})

	resp, err := req.Get(chaoxingAPIURL + "/work/task-list")
	if err != nil {
		return nil, fmt.Errorf("获取课程作业失败: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("获取课程作业失败, 状态码: %d", resp.StatusCode())
	}

	return resp.Body(), nil
}
