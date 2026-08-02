package client

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	elecDomain "github.com/domye/campus/internal/electricity/domain"
	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/httputil"
	"github.com/go-resty/resty/v2"
)

// ElectricityCredStore 电费系统公共凭证存储接口，用于避免依赖全局变量。
type ElectricityCredStore interface {
	GetElectricityCredential(ctx context.Context) (map[string]string, error)
	SetElectricityCredential(ctx context.Context, cookies map[string]string) error
}

// ElectricityClient 电费系统客户端
type ElectricityClient struct {
	http_client *resty.Client
	loginMu     sync.Mutex
	credStore   ElectricityCredStore
	username    string
	password    string
}

// NewElectricityClient 初始化电费系统客户端
func NewElectricityClient(transport *http.Transport, credStore ElectricityCredStore, proxyURL, username, password string) ElectricityClient {
	http_client := resty.New().
		SetBaseURL(constants.ElectricityBaseURL).
		SetTimeout(httputil.DefaultHTTPTimeout).
		SetRetryCount(2).
		SetRetryWaitTime(500 * time.Millisecond).
		SetTransport(transport).
		SetHeaders(map[string]string{
			"User-Agent":       constants.UA,
			"Accept":           "application/json, text/javascript, */*; q=0.01",
			"Content-Type":     "application/x-www-form-urlencoded; charset=UTF-8",
			"X-Requested-With": "XMLHttpRequest",
		}).
		OnBeforeRequest(httputil.InjectForgedIpHeaders)

	httputil.SetProxyFromEnv(http_client, proxyURL)

	return ElectricityClient{http_client: http_client, credStore: credStore, username: username, password: password}
}

// encryptElectricityPassword 加密电费系统密码
func encryptElectricityPassword(password string) (string, error) {
	pwdBase64 := base64.StdEncoding.EncodeToString([]byte(password))

	block, _ := pem.Decode([]byte("-----BEGIN PUBLIC KEY-----\n" + constants.ElectricityRSAPublicKey + "\n-----END PUBLIC KEY-----"))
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
func (c *ElectricityClient) ElectricityLogin(username, password string) (*elecDomain.ElectricityLoginResult, error) {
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

	resp, err := c.http_client.R().
		SetHeader("Referer", constants.ElectricityBaseURL+"/Account/Login").
		SetFormData(map[string]string{"username": username, "pwd": encryptedPwd}).
		SetResult(&result).
		Post("/Account/LoginService")

	if err != nil {
		return nil, fmt.Errorf("登录请求失败: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("登录请求失败，状态码: %d", resp.StatusCode())
	}

	loginResult := &elecDomain.ElectricityLoginResult{Code: result.Code, Msg: result.Msg}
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

// ensureLogin 确保 cookie 有效，无效则登录
func (c *ElectricityClient) ensureLogin() (map[string]string, error) {
	// 1. 无锁快速路径
	cookies, err := c.credStore.GetElectricityCredential(context.Background())
	if err == nil && cookies != nil {
		return cookies, nil
	}

	// 2. 上锁后 double-check，防止并发重复登录
	c.loginMu.Lock()
	defer c.loginMu.Unlock()

	cookies, err = c.credStore.GetElectricityCredential(context.Background())
	if err == nil && cookies != nil {
		return cookies, nil
	}

	loginResult, err := c.ElectricityLogin(c.username, c.password)
	if err != nil {
		return nil, fmt.Errorf("登录失败: %w", err)
	}
	if !loginResult.Success {
		return nil, fmt.Errorf("登录失败: %s", loginResult.Msg)
	}
	if err := c.credStore.SetElectricityCredential(context.Background(), loginResult.Cookies); err != nil {
		return nil, fmt.Errorf("保存凭证失败: %w", err)
	}
	return loginResult.Cookies, nil
}

// doRequest 执行单次请求
func (c *ElectricityClient) doRequest(method, path string, body map[string]string, result any, cookies map[string]string) error {
	req := c.http_client.R()
	httputil.SetCookies(req, cookies)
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
func checkUnauthorized(result any) bool {
	if r, ok := result.(elecDomain.HasCode); ok {
		return r.GetCode() == 10001
	}
	return false
}

// ElectricityRequest 电费系统通用请求（自动登录、自动重试）
func (c *ElectricityClient) ElectricityRequest(method, path string, body map[string]string, result any) error {
	cookies, err := c.ensureLogin()
	if err != nil {
		return err
	}

	// 第一次请求
	if err := c.doRequest(method, path, body, result, cookies); err != nil {
		return err
	}

	// 检查是否未授权
	if checkUnauthorized(result) {
		// 重新登录
		loginResult, err := c.ElectricityLogin(c.username, c.password)
		if err != nil {
			return fmt.Errorf("重新登录失败: %w", err)
		}
		if !loginResult.Success {
			return fmt.Errorf("重新登录失败: %s", loginResult.Msg)
		}
		if err := c.credStore.SetElectricityCredential(context.Background(), loginResult.Cookies); err != nil {
			return fmt.Errorf("保存凭证失败: %w", err)
		}

		// 重试请求
		return c.doRequest(method, path, body, result, loginResult.Cookies)
	}

	return nil
}

// GetRoomChargeInfo 查询房间充值信息（含 room_id），房间无效返回上游错误。
// 支持并发调用：内部通过 ElectricityRequest 自动登录与重登。
func (c *ElectricityClient) GetRoomChargeInfo(xiaoqu, ldId, roomNo, etype string) (*elecDomain.ElectricityRoomInfo, error) {
	result := &elecDomain.ElectricityRoomInfoResponse{}
	err := c.ElectricityRequest("POST", "/Charge/GetIMS_AHUTService", map[string]string{
		"xiaoqu": xiaoqu, "ld_Id": ldId, "Room_No": roomNo, "etype": etype,
	}, result)
	if err != nil {
		return nil, err
	}
	if result.Code != 0 {
		return nil, fmt.Errorf("查询房间信息失败: %s", result.Msg)
	}
	if result.Data == nil {
		return nil, errors.New("查询房间信息失败: 未返回数据")
	}
	return result.Data, nil
}

// CreateIMSOrder 创建电费充值订单，返回平台订单号。
// 支持并发调用：内部通过 ElectricityRequest 自动登录与重登。
func (c *ElectricityClient) CreateIMSOrder(amt float64, xiaoqu, roomID string) (string, error) {
	result := &elecDomain.CreateIMSOrderResponse{}
	err := c.ElectricityRequest("POST", "/Charge/CreateIMSOrder", map[string]string{
		"amt": strconv.FormatFloat(amt, 'f', 2, 64), "xiaoqu": xiaoqu, "room_id": roomID,
	}, result)
	if err != nil {
		return "", err
	}
	if result.Code != 0 {
		return "", fmt.Errorf("创建订单失败: %s", result.Msg)
	}
	if result.Data == nil || result.Data.OrderNo == "" {
		return "", errors.New("创建订单失败: 未返回订单号")
	}
	return result.Data.OrderNo, nil
}

// GetWeChatPayURL 获取订单的微信 Native 支付链接（weixin://wxpay/bizpayurl?pr=...）。
// 链接存在时效，应下单后立即返回给用户；过期后需重新创建订单。
func (c *ElectricityClient) GetWeChatPayURL(orderNo string) (string, error) {
	cookies, err := c.ensureLogin()
	if err != nil {
		return "", err
	}

	payURL, err := c.fetchWeChatPayURL(orderNo, cookies)
	if err != nil {
		return "", err
	}
	if payURL != "" {
		return payURL, nil
	}

	// 未拿到支付链接（多为会话失效 302 到登录页），重登后重试一次。
	loginResult, err := c.ElectricityLogin(c.username, c.password)
	if err != nil {
		return "", fmt.Errorf("重新登录失败: %w", err)
	}
	if !loginResult.Success {
		return "", fmt.Errorf("重新登录失败: %s", loginResult.Msg)
	}
	if err := c.credStore.SetElectricityCredential(context.Background(), loginResult.Cookies); err != nil {
		return "", fmt.Errorf("保存凭证失败: %w", err)
	}
	payURL, err = c.fetchWeChatPayURL(orderNo, loginResult.Cookies)
	if err != nil {
		return "", err
	}
	if payURL == "" {
		return "", errors.New("获取微信支付链接失败: 订单不存在或已超时")
	}
	return payURL, nil
}

// fetchWeChatPayURL 单次发起支付请求并捕获 302 中的微信支付链接；非 QR 跳转返回空串。
// 通过共享 Transport 的自建 http.Client + ErrUseLastResponse 停在不跟随，避免影响 resty 主客户端。
func (c *ElectricityClient) fetchWeChatPayURL(orderNo string, cookies map[string]string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	httpClient := &http.Client{
		Transport: c.http_client.GetClient().Transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		strings.TrimRight(c.http_client.BaseURL, "/")+"/Pay/OrderPayment/?orderNo="+orderNo+"&payWay=WeiXinPay&subPayWayCode=", nil)
	if err != nil {
		return "", fmt.Errorf("构造支付请求失败: %w", err)
	}
	for name, value := range cookies {
		req.AddCookie(&http.Cookie{Name: name, Value: value})
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("发起支付请求失败: %w", err)
	}
	defer resp.Body.Close()

	loc := resp.Header.Get("Location")
	if loc == "" {
		return "", nil
	}
	redirectURL, err := url.Parse(loc)
	if err != nil {
		return "", fmt.Errorf("解析支付跳转地址失败: %w", err)
	}
	if !strings.Contains(redirectURL.Path, "WeiXinPayQR") {
		return "", nil
	}
	payURL := redirectURL.Query().Get("url")
	if payURL == "" {
		return "", nil
	}
	return payURL, nil
}

// GetChargeOrderStatus 查询订单支付状态，返回平台 TradeState（W=等待支付 S=支付成功）。
// 支持并发调用：内部通过 ElectricityRequest 自动登录与重登。
func (c *ElectricityClient) GetChargeOrderStatus(orderNo string) (string, error) {
	result := &elecDomain.GetOrderStatusResponse{}
	err := c.ElectricityRequest("POST", "/Pay/GetOrderStatusService", map[string]string{
		"orderNo": orderNo,
	}, result)
	if err != nil {
		return "", err
	}
	if result.Code != 0 {
		return "", fmt.Errorf("查询订单状态失败: %s", result.Msg)
	}
	if result.Data == nil {
		return "", errors.New("查询订单状态失败: 未返回数据")
	}
	return result.Data.TradeState, nil
}

// GetChargeOrderDetail 查询订单支付明细。
// 支持并发调用：内部通过 ElectricityRequest 自动登录与重登。
func (c *ElectricityClient) GetChargeOrderDetail(orderNo string) (*elecDomain.PayHistoryDetailData, error) {
	result := &elecDomain.PayHistoryDetailResponse{}
	err := c.ElectricityRequest("POST", "/Pay/PayHistoryDetailService", map[string]string{
		"tranNo": "", "orderNo": orderNo,
	}, result)
	if err != nil {
		return nil, err
	}
	if result.Code != 0 {
		return nil, fmt.Errorf("查询支付明细失败: %s", result.Msg)
	}
	if result.Data == nil {
		return nil, errors.New("查询支付明细失败: 未返回数据")
	}
	return result.Data, nil
}
