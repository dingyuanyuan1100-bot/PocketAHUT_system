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
			ip := common.RandomIP()
			req.SetHeaders(map[string]string{
				"X-Forwarded-For": ip,
				"X-Real-IP":       ip,
				"Remote-Addr":     ip,
			})
			return nil
		})
		// 设置代理（调试用）
	Electricity.SetProxy("http://127.0.0.1:9000")
}

// encryptElectricityPassword 加密电费系统密码
// 加密流程：Base64编码 -> RSA加密 -> Base64编码
func encryptElectricityPassword(password string) (string, error) {
	// 第一步：Base64 编码密码
	pwdBase64 := base64.StdEncoding.EncodeToString([]byte(password))

	// 第二步：解析 RSA 公钥
	block, _ := pem.Decode([]byte("-----BEGIN PUBLIC KEY-----\n" + common.ElectricityRSAPublicKey + "\n-----END PUBLIC KEY-----"))
	if block == nil {
		return "", errors.New("failed to parse PEM block containing the public key")
	}

	pubKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return "", fmt.Errorf("failed to parse public key: %w", err)
	}

	rsaPubKey, ok := pubKey.(*rsa.PublicKey)
	if !ok {
		return "", errors.New("not an RSA public key")
	}

	// 第三步：RSA 加密
	encryptedBytes, err := rsa.EncryptPKCS1v15(rand.Reader, rsaPubKey, []byte(pwdBase64))
	if err != nil {
		return "", fmt.Errorf("failed to encrypt password: %w", err)
	}

	// 第四步：Base64 编码加密结果
	return base64.StdEncoding.EncodeToString(encryptedBytes), nil
}

// ElectricityLoginResponse 登录响应
type ElectricityLoginResponse struct {
	Code int    `json:"Code"`
	Msg  string `json:"Msg"`
	Data any    `json:"Data"`
}

// ElectricityLogin 电费系统登录
func ElectricityLogin(username, password string) (*types.ElectricityLoginResult, error) {
	// 加密密码
	encryptedPwd, err := encryptElectricityPassword(password)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}

	// 构造请求参数
	data := map[string]string{
		"username": username,
		"pwd":      encryptedPwd,
	}

	var result ElectricityLoginResponse
	resp, err := Electricity.R().
		SetHeader("Referer", common.ElectricityBaseURL+"/Account/Login").
		SetFormData(data).
		SetResult(&result).
		Post("/Account/LoginService")

	if err != nil {
		return nil, fmt.Errorf("登录请求失败: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("登录请求失败，状态码: %d", resp.StatusCode())
	}

	loginResult := &types.ElectricityLoginResult{
		Code: result.Code,
		Msg:  result.Msg,
	}

	if result.Code == 0 {
		loginResult.Success = true
		// 获取 cookies
		cookies := resp.Cookies()
		loginResult.Cookies = make(map[string]string)
		for _, cookie := range cookies {
			loginResult.Cookies[cookie.Name] = cookie.Value
		}
	} else {
		loginResult.Success = false
	}

	return loginResult, nil
}

// ErrUnauthorized 未授权错误
var ErrUnauthorized = errors.New("unauthorized")

// ElectricityRequest 通用请求（带 cookie 管理）
func ElectricityRequest(method, path string, params map[string]string, body map[string]string, result *types.ElectricityBalanceResponse, cookies map[string]string) error {
	req := Electricity.R()

	// 设置 cookies
	for name, value := range cookies {
		req.SetCookie(&http.Cookie{
			Name:  name,
			Value: value,
		})
	}

	if params != nil {
		req.SetQueryParams(params)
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

	// 检查业务返回码是否为未授权（10001）
	if result.Code == 10001 {
		return ErrUnauthorized
	}

	return nil
}

// ElectricityRequestWithRetry 带重试的请求（自动刷新 cookie）
func ElectricityRequestWithRetry(method, path string, params map[string]string, body map[string]string, result *types.ElectricityBalanceResponse) error {
	// 从 Redis 获取公共账号的 cookies
	cookies, err := common.GetElectricityCredential()
	if err != nil || cookies == nil {
		// 没有缓存的 cookies，尝试登录
		loginResult, loginErr := ElectricityLogin(common.ElectricityUsername, common.ElectricityPassword)
		if loginErr != nil {
			return fmt.Errorf("登录失败: %w", loginErr)
		}

		if !loginResult.Success {
			return fmt.Errorf("登录失败: %s", loginResult.Msg)
		}

		// 保存 cookies
		if saveErr := common.SetElectricityCredential(loginResult.Cookies); saveErr != nil {
			return fmt.Errorf("保存凭证失败: %w", saveErr)
		}

		cookies = loginResult.Cookies
	}

	// 发起请求
	err = ElectricityRequest(method, path, params, body, result, cookies)
	if err != nil {
		// 如果是未授权，重新登录
		if errors.Is(err, ErrUnauthorized) {
			loginResult, loginErr := ElectricityLogin(common.ElectricityUsername, common.ElectricityPassword)
			if loginErr != nil {
				return fmt.Errorf("重新登录失败: %w", loginErr)
			}

			if !loginResult.Success {
				return fmt.Errorf("重新登录失败: %s", loginResult.Msg)
			}

			// 保存新的 cookies
			if saveErr := common.SetElectricityCredential(loginResult.Cookies); saveErr != nil {
				return fmt.Errorf("保存凭证失败: %w", saveErr)
			}

			// 重试请求
			return ElectricityRequest(method, path, params, body, result, loginResult.Cookies)
		}
		return err
	}

	return nil
}
