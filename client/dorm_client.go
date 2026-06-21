package client

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	"github.com/domye/campus/model"
	"github.com/domye/campus/types"
	"github.com/go-resty/resty/v2"
)

type DormClient struct {
	http_client *resty.Client
}

// InitDormClient 初始化dorm客户端
// 传入 *http.Transport 以在不同 Client 间共享连接池
func NewDormClient(transport *http.Transport) DormClient {

	http_client := resty.New().
		SetBaseURL(common.DormBaseURL).
		SetTimeout(common.DefaultHTTPTimeout).
		SetRetryCount(common.DefaultRetryCount).
		SetRetryWaitTime(common.DefaultRetryWaitTime).
		SetHeader("User-Agent", common.UA).
		SetTransport(transport).
		OnBeforeRequest(common.InjectForgedIpHeaders)
	
	common.SetProxyFromEnv(http_client)

	return DormClient{http_client: http_client}
}

// GenerateDormSign 生成签名
func GenerateDormSign(apiPath, token string) string {
	timestamp := time.Now().UnixMilli()
	apiURL := apiPath + "?sign="
	innerHash := common.MD5Hash(fmt.Sprintf("%d%s", timestamp, token))
	finalHash := common.MD5Hash(apiURL + innerHash)
	return finalHash + "1." + base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%d", timestamp)))
}

// DormRequest 通用请求（自动签名 + token刷新），支持 JSON body
func (c DormClient)DormRequest(userID, method, path string, params map[string]string, body any, result any) error {
	// 先获取系统用户信息（晚寝账号）
	sysUser, err := model.GetSysUserByUserID(context.Background(), userID, common.DormSysCode)
	if err != nil {
		return errors.New("未绑定晚寝系统")
	}

	// 解密密码
	plainPwd, err := decryptSysPassword(sysUser.Password)
	if err != nil {
		return fmt.Errorf("密码解密失败: %w", err)
	}

	// 用晚寝账号查询凭证
	token, err := common.GetSysCredential(context.Background(), sysUser.Username, common.DormSysCode)
	if err != nil || token == nil {
		// Redis 中没有 token，重新登录
		loginResp, err := c.DormLogin(sysUser.Username, plainPwd)
		if err != nil {
			return fmt.Errorf("登录失败: %w", err)
		}
		token = &common.SysCredential{Token: loginResp.RefreshToken}
	}

	parsedURL, _ := url.Parse(path)
	apiPath := parsedURL.Path

	doRequest := func(tok string) (int, error) {
		req := c.http_client.R().
			SetHeader("FlySource-Auth", "bearer "+tok).
			SetHeader("FlySource-sign", GenerateDormSign(apiPath, tok))

		if params != nil {
			req.SetQueryParams(params)
		}
		if body != nil {
			req.SetBody(body)
		}

		var errResp map[string]interface{}
		req.SetError(&errResp)

		var resp *resty.Response
		switch strings.ToUpper(method) {
		case "GET":
			resp, err = req.SetResult(result).Get(path)
		case "POST":
			resp, err = req.SetResult(result).Post(path)
		default:
			return 0, fmt.Errorf("不支持的请求方法: %s", method)
		}

		if err != nil {
			return 0, err
		}
		return resp.StatusCode(), nil
	}

	statusCode, err := doRequest(token.Token)
	if err != nil {
		return err
	}

	// 401 则刷新 token 重试
	if statusCode == 401 {
		loginResp, err := c.DormLogin(sysUser.Username, plainPwd)
		if err != nil {
			return fmt.Errorf("重新登录失败: %w", err)
		}

		if _, err := doRequest(loginResp.RefreshToken); err != nil {
			return err
		}
	}

	return nil
}

// DormLogin 登录晚寝系统
func (c DormClient)DormLogin(username, password string) (*types.DormLoginResponse, error) {
	var result types.DormLoginResponse
	var errResp map[string]any

	resp, err := c.http_client.R().
		SetHeaders(map[string]string{
			"Authorization": common.DormBasicAuth,
			"Content-Type":  "application/x-www-form-urlencoded",
		}).
		SetFormData(map[string]string{
			"tenantId":   "000000",
			"username":   username,
			"password":   common.MD5Hash(password),
			"type":       "account",
			"grant_type": "password",
			"scope":      "all",
		}).
		SetResult(&result).
		SetError(&errResp).
		Post("/api/flySource-auth/oauth/token")

	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}

	if !resp.IsSuccess() {
		if msg, ok := errResp["msg"].(string); ok {
			return nil, errors.New(msg)
		}
		return nil, fmt.Errorf("登录失败: %s", resp.Status())
	}

	if result.RefreshToken == "" {
		return nil, errors.New("登录失败，未获取到 token")
	}

	if err := common.SetSysCredential(context.Background(), username, common.DormSysCode, result.RefreshToken); err != nil {
		return nil, fmt.Errorf("存储凭证失败: %w", err)
	}

	return &result, nil
}

// GetDormWechatConfig 获取微信签名配置
func (c DormClient)GetDormWechatConfig(username string) (*types.DormWechatConfigResponse, error) {
	// 构建页面URL（需要双重URL编码）
	pageURL := fmt.Sprintf("https://xskq.ahut.edu.cn/wise/pages/ssgl/dormsign?taskId=%s&autoSign=1&scanSign=0&userId=%s", config.DormTaskID(), username)
	// 对页面URL进行双重编码
	doubleEncodedURL := url.QueryEscape(url.QueryEscape(pageURL))
	// 构建微信API的完整URL
	wechatAPIURL := fmt.Sprintf("%s?configUrl=%s", common.DormWechatConfigURL, doubleEncodedURL)

	var result types.DormWechatConfigResponse
	err := c.DormRequest(username, "GET", wechatAPIURL, nil, nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// SendDormApiLog 发送API日志
func (c DormClient)SendDormApiLog(userID string) error {
	return c.DormRequest(userID, "POST", common.DormApiLogURL, nil, nil, nil)
}

// DoDormSign 执行签到
func (c DormClient)DoDormSign(userID string, signData *types.DormSignRequest) (*types.DormSignResponse, error) {
	var result types.DormSignResponse
	err := c.DormRequest(userID, "POST", common.DormSignURL, nil, signData, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// decryptSysPassword 使用 AES-256-GCM 解密子系统密码
// decryptSysPassword 解密子系统密码
func decryptSysPassword(encrypted string) (string, error) {
	passphrase := config.SysPasswordEncryptKey()
	if passphrase == "" {
		return encrypted, nil // 未配置密钥，视为明文
	}
	return common.DecryptSecret(encrypted, common.DeriveKey(passphrase))
}
