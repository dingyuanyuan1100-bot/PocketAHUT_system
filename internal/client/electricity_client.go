package client

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	elecDomain "github.com/domye/campus/internal/electricity/domain"
	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/operationoutcome"
	"github.com/domye/campus/pkg/session"
)

// ElectricityCredStore 电费系统公共凭证存储接口，用于避免依赖全局变量。
type ElectricityCredStore interface {
	GetElectricityCredential(ctx context.Context) (map[string]string, error)
	SetElectricityCredential(ctx context.Context, cookies map[string]string) error
}

// ElectricityClient 电费系统客户端
type ElectricityClient struct {
	BaseClient
	credMgr  *session.CredentialManager
	username string
	password string
}

// NewElectricityClient 初始化电费系统客户端
func NewElectricityClient(transport *http.Transport, credStore ElectricityCredStore, proxyURL, username, password string) ElectricityClient {
	httpClient := httputil.NewRestyClient(constants.ElectricityBaseURL, transport, proxyURL, map[string]string{
		"User-Agent":       constants.UA,
		"Accept":           "application/json, text/javascript, */*; q=0.01",
		"Content-Type":     "application/x-www-form-urlencoded; charset=UTF-8",
		"X-Requested-With": "XMLHttpRequest",
	}).OnBeforeRequest(httputil.InjectForgedIPHeaders())

	// 电费凭证存储为 cookies map（非 JSON token），通过序列化适配到统一 token 形态。
	// force 登录通过覆盖保存实现，无需独立删除接口。
	credMgr := session.NewCredentialManager(
		constants.ElectricitySysCode,
		func(ctx context.Context, key string) (string, bool, error) {
			cookies, err := credStore.GetElectricityCredential(ctx)
			if err != nil {
				return "", false, err
			}
			if cookies == nil {
				return "", false, nil
			}
			data, err := json.Marshal(cookies)
			if err != nil {
				return "", false, err
			}
			return string(data), true, nil
		},
		func(ctx context.Context, key, token string) error {
			var cookies map[string]string
			if err := json.Unmarshal([]byte(token), &cookies); err != nil {
				return err
			}
			return credStore.SetElectricityCredential(ctx, cookies)
		},
	)

	return ElectricityClient{
		BaseClient: NewBaseClient(httpClient),
		credMgr:    credMgr,
		username:   username,
		password:   password,
	}
}

// encryptElectricityPassword 加密电费系统密码
func encryptElectricityPassword(password string) (string, error) {
	pwdBase64 := base64.StdEncoding.EncodeToString([]byte(password))

	block, _ := pem.Decode([]byte("-----BEGIN PUBLIC KEY-----\nMIIBITANBgkqhkiG9w0BAQEFAAOCAQ4AMIIBCQKCAQBwpjFh5e65q6X/L3aRYGLsD2+jvGlzcQ/gwyeZSx/vvbLKf/OcqoUxWst6I8FVfChflFKrWpz2K9GWTeE+be1FSD83abG0TXE6xL7UX6+gbkU+1KfcbZjI8KOx4NJkY2+NG8CQ0g/MrEnYs1lA2j5b84byjPrLycoDg5Ia6yIpad5xFmRLJkwCZB4HdhvpPxDvrR6QtIhz5Q0qM2dSdXeMO11FidTZ9C3bARZ+CqysBTr77Z2NaOhUwSBvvZt/jpbkErSe9Fbv5efH7mVK+w9qPU/zYkUHKFzd1LVlbm1UQMeKCLwHtMyxMHugiOORT7J1hCFeVfU1/UlmSdEFNFK/AgMBAAE=\n-----END PUBLIC KEY-----"))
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

	encryptedBytes, err := rsa.EncryptPKCS1v15(rand.Reader, rsaPubKey, []byte(pwdBase64)) //nolint:staticcheck // 上游电费系统只接受 PKCS#1 v1.5 填充（与其前端 JS 一致），换 OAEP 会导致登录失败。
	if err != nil {
		return "", fmt.Errorf("failed to encrypt password: %w", err)
	}

	return base64.StdEncoding.EncodeToString(encryptedBytes), nil
}

// ElectricityLogin 电费系统登录
func (c *ElectricityClient) ElectricityLogin(ctx context.Context, username, password string) (*elecDomain.ElectricityLoginResult, error) {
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

	resp, err := c.NewRequest(ctx,
		WithHeaders(map[string]string{"Referer": constants.ElectricityBaseURL + "/Account/Login"}),
		WithForm(map[string]string{"username": username, "pwd": encryptedPwd}),
		WithResult(&result),
	).Post("/Account/LoginService")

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

// ensureLogin 确保 cookie 有效，无效则登录。
// 支持并发调用：内部 singleflight 合并同 key 登录。
func (c *ElectricityClient) ensureLogin(ctx context.Context) (map[string]string, error) {
	cred, err := c.credMgr.Ensure(ctx, "default", false, c.loginFn)
	if err != nil {
		return nil, err
	}
	return cred.Cookies, nil
}

// loginFn 电费系统登录，返回新凭证。
func (c *ElectricityClient) loginFn(ctx context.Context) (*session.CachedCredential, error) {
	loginResult, err := c.ElectricityLogin(ctx, c.username, c.password)
	if err != nil {
		return nil, fmt.Errorf("登录失败: %w", err)
	}
	if !loginResult.Success {
		return nil, fmt.Errorf("登录失败: %s", loginResult.Msg)
	}
	return &session.CachedCredential{Cookies: loginResult.Cookies}, nil
}

// reloginAndStore 强制重新登录电费系统并回写凭证，返回新 cookie。
// 供 ElectricityRequest / GetWeChatPayURL 复用，避免重复登录逻辑。
func (c *ElectricityClient) reloginAndStore(ctx context.Context) (map[string]string, error) {
	cred, err := c.credMgr.Ensure(ctx, "default", true, c.loginFn)
	if err != nil {
		return nil, err
	}
	return cred.Cookies, nil
}

// doRequest 执行单次请求
func (c *ElectricityClient) doRequest(ctx context.Context, method, path string, body map[string]string, result any, cookies map[string]string) error {
	req := c.NewRequest(ctx, WithCookies(cookies), WithForm(body), WithResult(result))
	if _, err := doByMethod(req, method, path); err != nil {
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

// electricityRequest executes an upstream request and optionally marks dispatch
// failures as effect-unknown. Login/relogin failures occur before a mutation is
// dispatched and therefore remain ordinary errors.
func (c *ElectricityClient) electricityRequest(ctx context.Context, method, path string, body map[string]string, result any, mutation bool) error {
	cookies, err := c.ensureLogin(ctx)
	if err != nil {
		return err
	}

	dispatch := func(cookies map[string]string) error {
		err := c.doRequest(ctx, method, path, body, result, cookies)
		if err != nil && mutation {
			return operationoutcome.MarkEffectUnknown(err)
		}
		return err
	}

	if err := dispatch(cookies); err != nil {
		return err
	}

	// A concrete unauthorized response proves this attempt did not succeed;
	// refresh credentials before a second dispatch.
	if checkUnauthorized(result) {
		cookies, err = c.reloginAndStore(ctx)
		if err != nil {
			return err
		}
		return dispatch(cookies)
	}

	return nil
}

// ElectricityRequest is the generic non-mutating/request-shaped entry point.
func (c *ElectricityClient) ElectricityRequest(ctx context.Context, method, path string, body map[string]string, result any) error {
	return c.electricityRequest(ctx, method, path, body, result, false)
}

// GetRoomChargeInfo 查询房间充值信息（含 room_id），房间无效返回上游错误。
// 支持并发调用：内部通过 ElectricityRequest 自动登录与重登。
func (c *ElectricityClient) GetRoomChargeInfo(ctx context.Context, xiaoqu, ldID, roomNo, etype string) (*elecDomain.ElectricityRoomInfo, error) {
	result := &elecDomain.ElectricityRoomInfoResponse{}
	err := c.ElectricityRequest(ctx, "POST", "/Charge/GetIMS_AHUTService", map[string]string{
		"xiaoqu": xiaoqu, "ld_Id": ldID, "Room_No": roomNo, "etype": etype,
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
func (c *ElectricityClient) CreateIMSOrder(ctx context.Context, amt float64, xiaoqu, roomID string) (string, error) {
	result := &elecDomain.CreateIMSOrderResponse{}
	err := c.electricityRequest(ctx, "POST", "/Charge/CreateIMSOrder", map[string]string{
		"amt": strconv.FormatFloat(amt, 'f', 2, 64), "xiaoqu": xiaoqu, "room_id": roomID,
	}, result, true)
	if err != nil {
		return "", err
	}
	if result.Code != 0 {
		return "", fmt.Errorf("创建订单失败: %s", result.Msg)
	}
	if result.Data == nil || result.Data.OrderNo == "" {
		return "", operationoutcome.MarkEffectUnknown(errors.New("创建订单成功响应缺少订单号"))
	}
	return result.Data.OrderNo, nil
}

// GetWeChatPayURL 获取订单的微信 Native 支付链接（weixin://wxpay/bizpayurl?pr=...）。
// 链接存在时效，应下单后立即返回给用户；过期后需重新创建订单。
func (c *ElectricityClient) GetWeChatPayURL(ctx context.Context, orderNo string) (string, error) {
	cookies, err := c.ensureLogin(ctx)
	if err != nil {
		return "", err
	}

	payURL, err := c.fetchWeChatPayURL(ctx, orderNo, cookies)
	if err != nil {
		return "", err
	}
	if payURL != "" {
		return payURL, nil
	}

	// 未拿到支付链接（多为会话失效 302 到登录页），重登后重试一次。
	freshCookies, err := c.reloginAndStore(ctx)
	if err != nil {
		return "", err
	}
	payURL, err = c.fetchWeChatPayURL(ctx, orderNo, freshCookies)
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
func (c *ElectricityClient) fetchWeChatPayURL(ctx context.Context, orderNo string, cookies map[string]string) (string, error) {
	fetchCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	httpClient := &http.Client{
		Transport: c.Transport(),
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	req, err := http.NewRequestWithContext(fetchCtx, http.MethodGet,
		strings.TrimRight(c.BaseURL(), "/")+"/Pay/OrderPayment/?orderNo="+orderNo+"&payWay=WeiXinPay&subPayWayCode=", nil)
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
func (c *ElectricityClient) GetChargeOrderStatus(ctx context.Context, orderNo string) (string, error) {
	result := &elecDomain.GetOrderStatusResponse{}
	err := c.ElectricityRequest(ctx, "POST", "/Pay/GetOrderStatusService", map[string]string{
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
func (c *ElectricityClient) GetChargeOrderDetail(ctx context.Context, orderNo string) (*elecDomain.PayHistoryDetailData, error) {
	result := &elecDomain.PayHistoryDetailResponse{}
	err := c.ElectricityRequest(ctx, "POST", "/Pay/PayHistoryDetailService", map[string]string{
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
