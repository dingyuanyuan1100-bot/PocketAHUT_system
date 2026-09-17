package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	elecDomain "github.com/domye/campus/internal/electricity/domain"
	"github.com/domye/campus/internal/vpncas/cas"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/operationoutcome"
	"github.com/domye/campus/pkg/session"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
)

// VpnCredResolver 智慧校园账号解析器：按 userID 取用户绑定的 vpncas 账号密码。
type VpnCredResolver interface {
	ResolveByUserID(ctx context.Context, userID, sysCode, notBoundMsg string) (account, password string, err error)
	// RequireBinding 校验绑定仍存在；缓存只是性能层，复用前必须确认授权未撤销。
	RequireBinding(ctx context.Context, userID, sysCode, notBoundMsg string) error
}

// ElectricityClient 电费系统客户端。
//
// 凭证为**用户维度**：用户的智慧校园(vpncas)账号 → CAS 登录取 idToken →
// 请求电费系统 /sso/cas/ 换取 EF.* 会话 cookie，全程不接触电费系统密码。
// 并发语义：同 userID 的并发调用由 singleflight 合并为一次登录。
type ElectricityClient struct {
	BaseClient
	credMgr  *session.CredentialManager
	vpnCreds VpnCredResolver
	cas      cas.CASLoginer
}

// NewElectricityClient 初始化电费系统客户端。
func NewElectricityClient(transport *http.Transport, credStore extSysUserCache.SysCredentialRepoInterface, vpnCreds VpnCredResolver, casLoginer cas.CASLoginer, proxyURL string) ElectricityClient {
	httpClient := httputil.NewRestyClient(ElectricityBaseURL, transport, proxyURL, map[string]string{
		"User-Agent":       UA,
		"Accept":           "application/json, text/javascript, */*; q=0.01",
		"Content-Type":     "application/x-www-form-urlencoded; charset=UTF-8",
		"X-Requested-With": "XMLHttpRequest",
	}).OnBeforeRequest(httputil.InjectForgedIPHeaders())

	// 会话 cookie 以 JSON map 存于 sys_cred:<userID> 的 electricity 槽位。
	// force 登录通过覆盖保存实现，无需独立删除接口。
	credMgr := session.NewCredentialManager(
		extSysUserCache.ElectricitySysCode,
		func(ctx context.Context, userID string) (string, bool, error) {
			cred, err := credStore.Get(ctx, userID, extSysUserCache.ElectricitySysCode)
			if err != nil {
				return "", false, err
			}
			if cred == nil || cred.Token == "" {
				return "", false, nil
			}
			return cred.Token, true, nil
		},
		func(ctx context.Context, userID, token string) error {
			return credStore.Set(ctx, userID, extSysUserCache.ElectricitySysCode, token)
		},
	)

	return ElectricityClient{
		BaseClient: NewBaseClient(httpClient),
		credMgr:    credMgr,
		vpnCreds:   vpnCreds,
		cas:        casLoginer,
	}
}

// ssoLogin 用用户绑定的智慧校园账号换取电费系统会话 cookie。
func (c *ElectricityClient) ssoLogin(ctx context.Context, userID string) (*session.CachedCredential, error) {
	account, password, err := c.vpnCreds.ResolveByUserID(ctx, userID, extSysUserCache.VpnCasSysCode, "请先绑定智慧校园账号")
	if err != nil {
		return nil, err
	}
	idToken, err := c.cas.LoginByCAS(ctx, account, password, vpncasDomain.SuperAppPageService)
	if err != nil {
		return nil, fmt.Errorf("智慧校园登录失败: %w", err)
	}
	return c.exchangeIDToken(ctx, idToken)
}

// exchangeIDToken 请求电费系统 CAS 免密入口，用 idToken 换取会话 cookie。
// 上游以 302 + Set-Cookie 响应，故不跟随重定向。
func (c *ElectricityClient) exchangeIDToken(ctx context.Context, idToken string) (*session.CachedCredential, error) {
	fetchCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	httpClient := &http.Client{
		Transport: c.Transport(),
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	endpoint := strings.TrimRight(c.BaseURL(), "/") + ElectricitySSOPath +
		"?" + ElectricityIDTokenParam + "=" + url.QueryEscape(idToken) +
		"&redirectUrl=" + url.QueryEscape(ElectricitySSORedirect)
	req, err := http.NewRequestWithContext(fetchCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("构造电费免密请求失败: %w", err)
	}
	req.Header.Set("User-Agent", UA)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("发起电费免密请求失败: %w", err)
	}
	defer resp.Body.Close()

	cookies := make(map[string]string)
	for _, ck := range resp.Cookies() {
		cookies[ck.Name] = ck.Value
	}
	if cookies[ElectricitySessionCookie] == "" {
		return nil, fmt.Errorf("电费免密登录失败：未获得会话 cookie（状态码 %d）", resp.StatusCode)
	}
	return &session.CachedCredential{Cookies: cookies}, nil
}

// ensureLogin 确保该用户的 cookie 有效，无效则免密登录。
// 缓存命中时仍需校验绑定：解绑后应立即失效，而不是等凭证过期。
func (c *ElectricityClient) ensureLogin(ctx context.Context, userID string) (map[string]string, error) {
	guard := func(ctx context.Context) error {
		return c.vpnCreds.RequireBinding(ctx, userID, extSysUserCache.VpnCasSysCode, "请先绑定智慧校园账号")
	}
	cred, err := c.credMgr.EnsureWithCacheGuard(ctx, userID, false, guard, c.loginFn(userID))
	if err != nil {
		return nil, err
	}
	return cred.Cookies, nil
}

// loginFn 返回绑定到该 userID 的登录闭包。
func (c *ElectricityClient) loginFn(userID string) func(context.Context) (*session.CachedCredential, error) {
	return func(ctx context.Context) (*session.CachedCredential, error) {
		return c.ssoLogin(ctx, userID)
	}
}

// reloginAndStore 强制重新免密登录并回写凭证，返回新 cookie。
// 供 ElectricityRequest / GetWeChatPayURL 复用，避免重复登录逻辑。
func (c *ElectricityClient) reloginAndStore(ctx context.Context, userID string) (map[string]string, error) {
	cred, err := c.credMgr.Ensure(ctx, userID, true, c.loginFn(userID))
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
func (c *ElectricityClient) electricityRequest(ctx context.Context, userID int, method, path string, body map[string]string, result any, mutation bool) error {
	key := strconv.Itoa(userID)
	cookies, err := c.ensureLogin(ctx, key)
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
		cookies, err = c.reloginAndStore(ctx, key)
		if err != nil {
			return err
		}
		return dispatch(cookies)
	}

	return nil
}

// ElectricityRequest is the generic non-mutating/request-shaped entry point.
func (c *ElectricityClient) ElectricityRequest(ctx context.Context, userID int, method, path string, body map[string]string, result any) error {
	return c.electricityRequest(ctx, userID, method, path, body, result, false)
}

// GetRoomChargeInfo 查询房间充值信息（含 room_id），房间无效返回上游错误。
// 支持并发调用：内部通过 ElectricityRequest 自动登录与重登。
func (c *ElectricityClient) GetRoomChargeInfo(ctx context.Context, userID int, xiaoqu, ldID, roomNo, etype string) (*elecDomain.ElectricityRoomInfo, error) {
	result := &elecDomain.ElectricityRoomInfoResponse{}
	err := c.ElectricityRequest(ctx, userID, "POST", "/Charge/GetIMS_AHUTService", map[string]string{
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
func (c *ElectricityClient) CreateIMSOrder(ctx context.Context, userID int, amt float64, xiaoqu, roomID string) (string, error) {
	result := &elecDomain.CreateIMSOrderResponse{}
	err := c.electricityRequest(ctx, userID, "POST", "/Charge/CreateIMSOrder", map[string]string{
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
func (c *ElectricityClient) GetWeChatPayURL(ctx context.Context, userID int, orderNo string) (string, error) {
	key := strconv.Itoa(userID)
	cookies, err := c.ensureLogin(ctx, key)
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
	freshCookies, err := c.reloginAndStore(ctx, key)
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
func (c *ElectricityClient) GetChargeOrderStatus(ctx context.Context, userID int, orderNo string) (string, error) {
	result := &elecDomain.GetOrderStatusResponse{}
	err := c.ElectricityRequest(ctx, userID, "POST", "/Pay/GetOrderStatusService", map[string]string{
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
func (c *ElectricityClient) GetChargeOrderDetail(ctx context.Context, userID int, orderNo string) (*elecDomain.PayHistoryDetailData, error) {
	result := &elecDomain.PayHistoryDetailResponse{}
	err := c.ElectricityRequest(ctx, userID, "POST", "/Pay/PayHistoryDetailService", map[string]string{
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
