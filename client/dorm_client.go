package client

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/dao"
	"github.com/domye/campus/model"
	"github.com/go-resty/resty/v2"
)

// Dorm dorm客户端
var Dorm *resty.Client

// InitDormClient 初始化dorm客户端
func InitDormClient() {
	Dorm = resty.New().
		SetBaseURL(common.DormBaseURL).
		SetTimeout(10 * time.Second).
		SetRetryCount(2).
		SetRetryWaitTime(500 * time.Millisecond).
		SetHeaders(map[string]string{
			"User-Agent": common.UA,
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
}

// GenerateDormSign 生成签名
func GenerateDormSign(apiPath, token string) string {
	timestamp := time.Now().UnixMilli()
	apiURL := apiPath + "?sign="
	innerHash := common.MD5Hash(fmt.Sprintf("%d%s", timestamp, token))
	finalHash := common.MD5Hash(apiURL + innerHash)
	return finalHash + "1." + base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%d", timestamp)))
}

// DormRequest 通用请求（自动签名 + token刷新）
func DormRequest(userID int, method, path string, params map[string]string, result any) error {
	token, err := common.GetSysCredential(userID, common.DormSysCode)
	if err != nil || token == nil {
		return errors.New("未绑定晚寝系统")
	}

	parsedURL, _ := url.Parse(path)
	apiPath := parsedURL.Path

	doRequest := func(tok string) (int, error) {
		req := Dorm.R().
			SetHeader("FlySource-Auth", "bearer "+tok).
			SetHeader("FlySource-sign", GenerateDormSign(apiPath, tok))

		if params != nil {
			req.SetQueryParams(params)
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
		sysUser, err := dao.GetSysUserByUserID(userID, common.DormSysCode)
		if err != nil {
			return errors.New("未绑定晚寝系统")
		}

		loginResp, err := DormLogin(sysUser.Username, sysUser.Password)
		if err != nil {
			return fmt.Errorf("重新登录失败: %w", err)
		}

		if err := common.SetSysCredential(userID, common.DormSysCode, loginResp.RefreshToken); err != nil {
			return fmt.Errorf("更新凭证失败: %w", err)
		}

		if _, err := doRequest(loginResp.RefreshToken); err != nil {
			return err
		}
	}

	return nil
}

// DormLogin 登录晚寝系统
func DormLogin(username, password string) (*model.DormLoginResponse, error) {
	var result model.DormLoginResponse
	var errResp map[string]interface{}

	resp, err := Dorm.R().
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
	num, err := strconv.Atoi(username)
	// 必须处理错误（字符串不是数字时会报错）
	if err != nil {
		fmt.Println("转换失败:", err)
	}
	if err := common.SetSysCredential(num, common.DormSysCode, result.RefreshToken); err != nil {
		return nil, fmt.Errorf("存储凭证失败: %w", err)
	}

	return &result, nil
}
