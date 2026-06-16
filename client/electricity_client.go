package client

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/types"
	"github.com/go-resty/resty/v2"
)

// Electricity 电费系统客户端
var Electricity *resty.Client

// InitElectricityClient 初始化电费系统客户端
func InitElectricityClient() {
	Electricity = resty.New().
		SetBaseURL(common.ElectricityBaseURL).
		SetTimeout(10 * time.Second).
		SetRetryCount(2).
		SetRetryWaitTime(500 * time.Millisecond).
		SetHeaders(map[string]string{
			"User-Agent":       common.UA,
			"Accept":           "application/json, text/javascript, */*; q=0.01",
			"Content-Type":     "application/x-www-form-urlencoded; charset=UTF-8",
			"X-Requested-With": "XMLHttpRequest",
		}).
		SetTransport(&http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 20,
			IdleConnTimeout:     90 * time.Second,
		}).
		OnBeforeRequest(func(c *resty.Client, req *resty.Request) error {
			ip := common.RandomIpAddrV4()
			req.SetHeaders(map[string]string{
				"X-Forwarded-For": ip,
				"X-Real-IP":       ip,
				"Remote-Addr":     ip,
			})
			return nil
		})
	// 根据环境变量 CLIENT_HTTP_PROXY 设置代理
	if proxyURL := common.GetProxyURL(); proxyURL != "" {
		Electricity.SetProxy(proxyURL)
	}
}

// encryptElectricityPassword 加密电费系统密码
func encryptElectricityPassword(password string) (string, error) {
	pwdBase64 := base64.StdEncoding.EncodeToString([]byte(password))

	block, _ := pem.Decode([]byte("-----BEGIN PUBLIC KEY-----\n" + common.ElectricityRSAPublicKey + "\n-----END PUBLIC KEY-----"))
	if block == nil {
		return "", errors.New("failed to parse PEM block")
	}

	pubKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return "", fmt.Errorf("failed to parse public key: %w", err)
	}

	rsaPubKey, ok := pubKey.(*rsa.PublicKey)
	if !ok {
		return "", errors.New("not an RSA public key")
	}

	encryptedBytes, err := rsa.EncryptPKCS1v15(rand.Reader, rsaPubKey, []byte(pwdBase64))
	if err != nil {
		return "", fmt.Errorf("failed to encrypt password: %w", err)
	}

	return base64.StdEncoding.EncodeToString(encryptedBytes), nil
}

// ElectricityLogin 电费系统登录
func ElectricityLogin(username, password string) (*types.ElectricityLoginResult, error) {
	encryptedPwd, err := encryptElectricityPassword(password)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}

	// 内部响应结构
	var result struct {
		Code int    `json:"Code"`
		Msg  string `json:"Msg"`
		Data any    `json:"Data"`
	}

	resp, err := Electricity.R().
		SetHeader("Referer", common.ElectricityBaseURL+"/Account/Login").
		SetFormData(map[string]string{"username": username, "pwd": encryptedPwd}).
		SetResult(&result).
		Post("/Account/LoginService")

	if err != nil {
		return nil, fmt.Errorf("登录请求失败: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("登录请求失败，状态码: %d", resp.StatusCode())
	}

	loginResult := &types.ElectricityLoginResult{Code: result.Code, Msg: result.Msg}
	if result.Code == 0 {
		loginResult.Success = true
		cookies := resp.Cookies()
		loginResult.Cookies = make(map[string]string)
		for _, cookie := range cookies {
			loginResult.Cookies[cookie.Name] = cookie.Value
		}
	}

	return loginResult, nil
}

// electricityLoginMu 电费系统全局登录互斥锁，防止并发重新登录
var electricityLoginMu sync.Mutex

// ensureLogin 确保 cookie 有效，无效则登录
func ensureLogin() (map[string]string, error) {
	// 1. 无锁快速路径
	cookies, err := common.GetElectricityCredential()
	if err == nil && cookies != nil {
		return cookies, nil
	}

	// 2. 上锁后 double-check，防止并发重复登录
	electricityLoginMu.Lock()
	defer electricityLoginMu.Unlock()

	cookies, err = common.GetElectricityCredential()
	if err == nil && cookies != nil {
		return cookies, nil
	}

	loginResult, err := ElectricityLogin(common.ElectricityUsername, common.ElectricityPassword)
	if err != nil {
		return nil, fmt.Errorf("登录失败: %w", err)
	}
	if !loginResult.Success {
		return nil, fmt.Errorf("登录失败: %s", loginResult.Msg)
	}
	if err := common.SetElectricityCredential(loginResult.Cookies); err != nil {
		return nil, fmt.Errorf("保存凭证失败: %w", err)
	}
	return loginResult.Cookies, nil
}

// doRequest 执行单次请求
func doRequest[T any](method, path string, body map[string]string, result *T, cookies map[string]string) error {
	req := Electricity.R()
	for name, value := range cookies {
		req.SetCookie(&http.Cookie{Name: name, Value: value})
	}
	if body != nil {
		req.SetFormData(body)
	}

	var err error
	switch strings.ToUpper(method) {
	case "GET":
		_, err = req.SetResult(result).Get(path)
	case "POST":
		_, err = req.SetResult(result).Post(path)
	default:
		return fmt.Errorf("不支持的请求方法: %s", method)
	}

	if err != nil {
		return fmt.Errorf("请求失败: %w", err)
	}
	return nil
}

// checkUnauthorized 检查响应是否未授权（Code=10001）
func checkUnauthorized[T types.HasCode](result *T) bool {
	return (*result).GetCode() == 10001
}

// ElectricityDoRequest 通用请求（自动登录、自动重试）
func ElectricityDoRequest[T types.HasCode](method, path string, body map[string]string, result *T) error {
	cookies, err := ensureLogin()
	if err != nil {
		return err
	}

	// 第一次请求
	if err := doRequest(method, path, body, result, cookies); err != nil {
		return err
	}

	// 检查是否未授权
	if checkUnauthorized(result) {
		// 重新登录
		loginResult, err := ElectricityLogin(common.ElectricityUsername, common.ElectricityPassword)
		if err != nil {
			return fmt.Errorf("重新登录失败: %w", err)
		}
		if !loginResult.Success {
			return fmt.Errorf("重新登录失败: %s", loginResult.Msg)
		}
		if err := common.SetElectricityCredential(loginResult.Cookies); err != nil {
			return fmt.Errorf("保存凭证失败: %w", err)
		}

		// 重试请求
		return doRequest(method, path, body, result, loginResult.Cookies)
	}

	return nil
}
