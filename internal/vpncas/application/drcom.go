package application

import (
	"maps"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/domye/campus/internal/client"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/apperror"
)

// DrComSysCode Dr.COM 会话在 sys_credential 中的系统标识
const DrComSysCode = "drcom"

// SuperAppService 智慧校园登录地址（CAS service 参数，用于签发 ticket 换取 idToken）
const SuperAppService = "https://superapp.paas.ahut.edu.cn/page/index/index"

// LoginDrCom 自动认证登录 Dr.COM 校园网自助系统
// 流程：VPN 会话 → cas.paas 签发 ticket(302) → 解析 idToken → vTokenLogin?token= 建立 Dr.COM 会话。
// 全程复用 VPN CAS 会话，无需 Dr.COM 账号密码。
// 支持并发调用（singleflight 防并发登录）。
func (s *Service) LoginDrCom(ctx context.Context, vpnUser, vpnPass string) (map[string]string, error) {
	vpnCookies, err := s.ensureSession(ctx, vpnUser, vpnPass)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "智慧校园登录失败", err)
	}

	idToken, err := s.fetchIdToken(ctx, vpnUser, vpnPass, vpnCookies)
	if err != nil {
		// 旧 VPN 会话可能已失效（wengine ticket 过期但 CAS 侧仍显示已登录），强制重建后重试一次
		if rerr := s.reLogin(ctx, vpnUser, vpnPass); rerr != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "Dr.COM 自动登录失败", rerr)
		}
		freshCookies, cerr := s.ensureSession(ctx, vpnUser, vpnPass)
		if cerr != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "Dr.COM 自动登录失败", cerr)
		}
		idToken, err = s.fetchIdToken(ctx, vpnUser, vpnPass, freshCookies)
		if err != nil {
			return nil, err
		}
		vpnCookies = freshCookies
	}

	// 带 token 访问 vTokenLogin 建立 Dr.COM 会话
	hash := vpncasDomain.DomainToVpnHash(vpncasDomain.DrComHost)
	loginURL := fmt.Sprintf("%s/%s/%s%s?token=%s", client.VpnCasBaseURL, vpncasDomain.DrComScheme, hash, vpncasDomain.DrComVTokenLoginPath, idToken)
	body, err := s.vpnClient.ProxyRequest(ctx, "GET", loginURL, vpnCookies, nil, nil)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "Dr.COM 登录请求失败", err)
	}
	if !isDrComLoggedIn(body) {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "Dr.COM 自动登录失败，token 可能已过期")
	}

	// 合并 cookie：VPN + Dr.COM 应用会话
	merged := make(map[string]string, len(vpnCookies)+4)
	for k, v := range vpnCookies {
		merged[k] = v
	}
	if synced := s.cookieSyncWithCookies(ctx, vpnUser, vpnPass, merged, vpncasDomain.DrComHost, vpncasDomain.DrComScheme, "/Self/login"); synced != nil {
		for k, v := range synced {
			merged[k] = v
		}
	}
	if err := s.saveDrComCookies(ctx, vpnUser, merged); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "保存 Dr.COM 会话失败", err)
	}
	return merged, nil
}

// fetchIdToken 通过 cas.paas 签发 ticket(302)，解析出智慧校园 idToken
// 复用 VPN CAS 会话，不跟随重定向以捕获 Location 中的 ticket。
func (s *Service) fetchIdToken(ctx context.Context, vpnUser, vpnPass string, vpnCookies map[string]string) (string, error) {
	casInfo, ok := vpncasDomain.VpnHashMapping["cas"]
	if !ok {
		return "", errors.New("缺少 cas 映射")
	}
	// 先初始化 CAS 上游会话（TriggerSession + CookieSync），确保 wengine ticket 对 cas.paas 生效
	s.cookieSyncWithCookies(ctx, vpnUser, vpnPass, vpnCookies, casInfo.Host, casInfo.Protocol, "/cas/login")

	service := url.QueryEscape(SuperAppService)
	casURL := fmt.Sprintf("%s/%s/%s%s?service=%s", client.VpnCasBaseURL, casInfo.Protocol, casInfo.Hash, vpncasDomain.SsoLoginPath, service)

	location, err := s.vpnClient.GetLocation(ctx, vpnCookies, casURL)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "CAS ticket 获取失败", err)
	}
	ticket := extractTicket(location)
	if ticket == "" {
		return "", apperror.NewAppError(apperror.ErrCodeUpstreamError, "CAS 未返回 ticket")
	}
	idToken, err := extractIdToken(ticket)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "解析 idToken 失败", err)
	}
	return idToken, nil
}

// DrComRequest 通过 VPN 代理访问 Dr.COM 业务 API
// 会话过期（返回登录页）时自动重登一次。
// 支持并发调用。
func (s *Service) DrComRequest(ctx context.Context, vpnUser, vpnPass, method, path string, queryParams url.Values) ([]byte, error) {
	cookies, err := s.loadDrComCookies(ctx, vpnUser)
	if err != nil {
		cookies, err = s.LoginDrCom(ctx, vpnUser, vpnPass)
		if err != nil {
			return nil, err
		}
	}
	body, err := s.drcomRequestOnce(ctx, vpnUser, vpnPass, cookies, method, path, queryParams)
	if err != nil {
		return nil, err
	}
	if !isDrComLoginPage(body) {
		return body, nil
	}
	// 会话过期：重登一次
	if _, rerr := s.LoginDrCom(ctx, vpnUser, vpnPass); rerr != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "Dr.COM 会话刷新失败", rerr)
	}
	freshCookies, cerr := s.loadDrComCookies(ctx, vpnUser)
	if cerr != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "Dr.COM 会话刷新失败", cerr)
	}
	body, err = s.drcomRequestOnce(ctx, vpnUser, vpnPass, freshCookies, method, path, queryParams)
	if err != nil {
		return nil, err
	}
	if isDrComLoginPage(body) {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "Dr.COM 会话持续过期，请重新绑定校园网账号")
	}
	return body, nil
}

// drcomRequestOnce 单次 Dr.COM 请求（不含重登）
// 每次先确保 VPN 会话有效并合并进 cookies，避免缓存会话中 VPN ticket 过期。
func (s *Service) drcomRequestOnce(ctx context.Context, vpnUser, vpnPass string, cookies map[string]string, method, path string, queryParams url.Values) ([]byte, error) {
	// 合并最新 VPN 会话（wengine ticket），确保代理请求可用
	freshVPN, err := s.ensureSession(ctx, vpnUser, vpnPass)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "智慧校园登录失败", err)
	}
	maps.Copy(cookies, freshVPN)

	hash := vpncasDomain.DomainToVpnHash(vpncasDomain.DrComHost)
	vpnURL := fmt.Sprintf("%s/%s/%s%s", client.VpnCasBaseURL, vpncasDomain.DrComScheme, hash, path)
	if len(queryParams) > 0 {
		vpnURL += "?" + queryParams.Encode()
	}
	body, err := s.vpnClient.ProxyRequest(ctx, method, vpnURL, cookies, nil, map[string]string{
		"X-Requested-With": "XMLHttpRequest",
		"Accept":           "application/json, text/javascript, */*; q=0.01",
	})
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "Dr.COM 请求失败", err)
	}
	return body, nil
}

// ---------- 内部：Dr.COM 会话存储 ----------

func (s *Service) saveDrComCookies(ctx context.Context, vpnUser string, cookies map[string]string) error {
	data, err := json.Marshal(cookies)
	if err != nil {
		return err
	}
	return s.sysCredRepo.Set(ctx, vpnUser, DrComSysCode, string(data))
}

func (s *Service) loadDrComCookies(ctx context.Context, vpnUser string) (map[string]string, error) {
	cred, err := s.sysCredRepo.Get(ctx, vpnUser, DrComSysCode)
	if err != nil {
		return nil, err
	}
	if cred == nil || cred.Token == "" {
		return nil, errors.New("无 Dr.COM 会话")
	}
	if cred.UpdatedAt > 0 && time.Now().Unix()-cred.UpdatedAt >= int64(sessionTTL.Seconds()) {
		return nil, errors.New("Dr.COM 会话已过期")
	}
	var cookies map[string]string
	if err := json.Unmarshal([]byte(cred.Token), &cookies); err != nil {
		return nil, fmt.Errorf("解析 Dr.COM 会话失败: %w", err)
	}
	return cookies, nil
}

// ---------- 工具函数 ----------

// extractTicket 从 302 Location 中提取 ticket 参数
func extractTicket(location string) string {
	u, err := url.Parse(location)
	if err != nil {
		return ""
	}
	return u.Query().Get("ticket")
}

// extractIdToken 从 CAS ticket JWT 中解析 idToken 字段
// ticket 格式: header.payload.signature，payload 内嵌 idToken 字段（自身也是 JWT）。
func extractIdToken(ticket string) (string, error) {
	parts := strings.Split(ticket, ".")
	if len(parts) < 2 {
		return "", errors.New("ticket 格式非法")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", err
	}
	var claims struct {
		IDToken string `json:"idToken"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return "", err
	}
	if claims.IDToken == "" {
		return "", errors.New("ticket 中无 idToken")
	}
	return claims.IDToken, nil
}

// isDrComLoggedIn 判断响应是否为 Dr.COM 已登录页面（dashboard 特征）
func isDrComLoggedIn(body []byte) bool {
	return containsAny(body, []byte("已用时长"), []byte("账户余额"), []byte("userName"), []byte("您好"))
}

// isDrComLoginPage 判断响应是否为 Dr.COM 登录页
func isDrComLoginPage(body []byte) bool {
	return containsAny(body, []byte("欢迎登录用户自助服务系统"), []byte("login/verify"), []byte("请输入账号"))
}

func containsAny(body []byte, needles ...[]byte) bool {
	for _, n := range needles {
		if len(n) > 0 && bytes.Contains(body, n) {
			return true
		}
	}
	return false
}
