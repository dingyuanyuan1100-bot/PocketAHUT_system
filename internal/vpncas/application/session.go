package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"time"

	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	vpncasParser "github.com/domye/campus/internal/vpncas/infrastructure/parser"
	"github.com/domye/campus/pkg/apperror"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
)

// VpnSessionManager VPN 核心会话管理接口，仅包含 VPN 系统自身逻辑。
// 外部系统登录（SSO/form/token）由各 adapter 封装，不在此接口中。
// userID 为后端缓存 key（与其余 sys_cred 一致）；vpnUser/vpnPass 仅用于上游登录。
type VpnSessionManager interface {
	// EnsureSession 确保有效 VPN 会话，返回 cookies（singleflight 防并发）
	EnsureSession(ctx context.Context, userID, vpnUser, vpnPass string) (map[string]string, error)
	// FreshCookies 强制重登后返回新 cookies（供 adapter 内部重试使用）
	FreshCookies(ctx context.Context, userID, vpnUser, vpnPass string) (map[string]string, error)
	// SyncCookies 同步目标系统 cookie，自动处理 VPN 会话过期重登
	SyncCookies(ctx context.Context, userID, vpnUser, vpnPass string, cookies map[string]string, host, scheme, path string) map[string]string
	// ForceSyncCookies 强制同步（跳过缓存），用于登录后 post-auth 场景
	ForceSyncCookies(ctx context.Context, userID, vpnUser, vpnPass string, cookies map[string]string, host, scheme, path string) map[string]string
	// GetLocation 执行一次不跟随重定向的 GET，返回 Location header（供 adapter 提取 CAS ticket）
	GetLocation(ctx context.Context, cookies map[string]string, url string) (string, error)
	// LoginAndSync 深操作：确保 VPN 会话 + 同步目标系统 cookie + 按 sysCode 持久化。
	// 供 adapter 登录目标系统后单次调用，替代 EnsureSession→SyncCookies→SaveCookiesWithCode 三段编排。
	LoginAndSync(ctx context.Context, req LoginSyncRequest) (map[string]string, error)
	// DeleteCredential 清除指定系统的凭证缓存（VPN 会话过期时调用，下次 EnsureSession 自动重登）
	DeleteCredential(ctx context.Context, userID, sysCode string) error
	// SaveCookiesWithCode 按 sysCode 持久化 cookies（供 adapter 保存子系统会话）
	SaveCookiesWithCode(ctx context.Context, userID, sysCode string, cookies map[string]string) error
	// Proxy 通过 VPN 代理请求，遇登录页/session 过期自动重登重试（重试编排在 vpncas 内部）
	Proxy(ctx context.Context, req VpnProxyRequest) ([]byte, error)
	// ProxyRaw 发送一次原始 VPN 代理请求（不含重试/会话管理），供 adapter 内部流程使用
	ProxyRaw(ctx context.Context, method, url string, cookies map[string]string, formBody, headers map[string]string) ([]byte, error)
}

// LoginSyncRequest 深操作参数：目标系统登录所需凭证与持久化 sysCode。
// UserID 为后端缓存 key，VpnUser/VpnPass 用于上游登录。
type LoginSyncRequest struct {
	UserID  string
	VpnUser string
	VpnPass string
	SysCode string
}

// VpnProxyRequest VPN 代理请求参数（含重登参数与业务侧过期判定）
type VpnProxyRequest struct {
	UserID   string
	VpnUser  string
	VpnPass  string
	Method   string
	URL      string
	FormBody map[string]string
	Headers  map[string]string
	// Mutation declares semantic external effect. It is independent of HTTP method:
	// some upstream systems encode mutations as GET endpoints. When true, only a
	// transport failure returned after ProxyRequest dispatch is marked effect-unknown.
	Mutation bool
	// Cookies 调用方已持有的 VPN 会话 cookies（含目标系统同步结果）；nil 时 Proxy 内部 EnsureSession 获取。
	// VPN 会话失效后自动丢弃并重登，不残留过期 cookies。
	Cookies map[string]string
	// IsExpired 业务侧 session 过期判定；nil 表示仅检测 VPN 登录页
	IsExpired func([]byte) bool
	// ReLogin 业务侧重登回调：session 过期时由调用方提供重登逻辑，返回新 cookies
	ReLogin func(ctx context.Context) (map[string]string, error)
}

// ---------- 内部：会话管理 ----------

// sessionTTL VPN 会话有效期（与 wengine VPN ticket 一致，约 4 小时）
const sessionTTL = 4 * time.Hour

// ---------- 内部：Redis 凭证管理 ----------

// loadCookiesWithCode 读取指定系统（sysCode）的凭证 cookies，含 TTL 过期校验。
// userID 为后端缓存 key；label 仅用于错误文案；供 VpnCasSysCode/DrComSysCode 等凭证共用。
func (s *Service) loadCookiesWithCode(ctx context.Context, userID, sysCode, label string) (map[string]string, error) {
	cred, err := s.sysCredRepo.Get(ctx, userID, sysCode)
	if err != nil {
		return nil, err
	}
	if cred == nil || cred.Token == "" {
		return nil, errors.New("无" + label + "凭证")
	}
	// TTL 检查：UpdatedAt 距今超过 sessionTTL 视为过期（零迁移，旧数据无 UpdatedAt 视为过期触发重登）
	if cred.UpdatedAt > 0 && time.Now().Unix()-cred.UpdatedAt >= int64(sessionTTL.Seconds()) {
		return nil, errors.New(label + "凭证已过期")
	}
	var cookies map[string]string
	if err := json.Unmarshal([]byte(cred.Token), &cookies); err != nil {
		return nil, fmt.Errorf("解析%s凭证失败: %w", label, err)
	}
	return cookies, nil
}

// SaveCookiesWithCode 按 sysCode 持久化 cookies（公开方法，供 adapter 保存子系统会话）。
func (s *Service) SaveCookiesWithCode(ctx context.Context, userID, sysCode string, cookies map[string]string) error {
	data, err := json.Marshal(cookies)
	if err != nil {
		return err
	}
	return s.sysCredRepo.Set(ctx, userID, sysCode, string(data))
}

func (s *Service) loadCookies(ctx context.Context, userID string) (map[string]string, error) {
	return s.loadCookiesWithCode(ctx, userID, extSysUserCache.VpnCasSysCode, "智慧校园")
}

func (s *Service) saveCookies(ctx context.Context, userID string, cookies map[string]string) error {
	return s.SaveCookiesWithCode(ctx, userID, extSysUserCache.VpnCasSysCode, cookies)
}

// ---------- 内部：会话管理 ----------

// EnsureSession 确保有效会话（singleflight 防并发），返回当前 cookies。
// 供 VpnSessionManager 接口及包内各流程共用。
// account/password 为空时仅复用缓存，缓存失效返回 NOT_BOUND（不触发登录）。
func (s *Service) EnsureSession(ctx context.Context, userID, account, password string) (map[string]string, error) {
	v, err, _ := s.loginGroup.Do("login:"+userID, func() (any, error) {
		cookies, err := s.loadCookies(ctx, userID)
		if err == nil && vpncasParser.HasVpnTicket(cookies) {
			return cookies, nil
		}
		if account == "" || password == "" {
			return nil, apperror.NewAppError(apperror.ErrCodeNotBound, "智慧校园凭证缺失，请重新绑定")
		}
		if err := s.Login(ctx, userID, account, password); err != nil {
			return nil, fmt.Errorf("智慧校园登录失败: %w", err)
		}
		return s.loadCookies(ctx, userID)
	})
	if err != nil {
		return nil, err
	}
	cookies, ok := v.(map[string]string)
	if !ok {
		return nil, fmt.Errorf("会话 cookies 类型异常: %T", v)
	}
	return maps.Clone(cookies), nil
}

// reLogin 强制重新登录（singleflight 防并发）
func (s *Service) reLogin(ctx context.Context, userID, account, password string) error {
	_, err, _ := s.loginGroup.Do("relogin:"+userID, func() (any, error) {
		return nil, s.Login(ctx, userID, account, password)
	})
	return err
}

// FreshCookies 强制重登后返回新 cookies（reLogin + 重读）。
// 支持并发调用（reLogin 经 singleflight 防并发）。
func (s *Service) FreshCookies(ctx context.Context, userID, account, password string) (map[string]string, error) {
	if err := s.reLogin(ctx, userID, account, password); err != nil {
		return nil, err
	}
	return s.loadCookies(ctx, userID)
}

// refreshCookies 重新登录后更新本地 cookies map
func (s *Service) refreshCookies(ctx context.Context, userID, account, password string, cookies map[string]string) error {
	fresh, err := s.FreshCookies(ctx, userID, account, password)
	if err != nil {
		return err
	}
	maps.Copy(cookies, fresh)
	return nil
}

// ---------- 内部：深操作 ----------

// sysSyncTarget 目标系统 cookie 同步参数（sysCode → 登录后需持久化的目标系统）。
type sysSyncTarget struct {
	host   string
	scheme string
	path   string
}

// sysCodeSyncTargets sysCode → 目标系统 cookie 同步参数。
// 仅登记“登录后需持久化子系统会话”的系统（当前为 Dr.COM）。
var sysCodeSyncTargets = map[string]sysSyncTarget{
	extSysUserCache.DrComSysCode: {host: vpncasDomain.DrComHost, scheme: vpncasDomain.DrComScheme, path: "/Self/login"},
}

// LoginAndSync 深操作：确保 VPN 会话 + 同步目标系统 cookie + 按 sysCode 持久化。
// 供 adapter 登录目标系统后单次调用，替代 EnsureSession→SyncCookies→SaveCookiesWithCode 三段编排。
func (s *Service) LoginAndSync(ctx context.Context, req LoginSyncRequest) (map[string]string, error) {
	target, ok := sysCodeSyncTargets[req.SysCode]
	if !ok {
		return nil, fmt.Errorf("未知的系统标识: %s", req.SysCode)
	}
	vpnCookies, err := s.EnsureSession(ctx, req.UserID, req.VpnUser, req.VpnPass)
	if err != nil {
		return nil, err
	}
	if synced := s.cookieSync(ctx, req.UserID, req.VpnUser, req.VpnPass, vpnCookies, target.host, target.scheme, target.path, false); synced != nil {
		maps.Copy(vpnCookies, synced)
	}
	if err := s.SaveCookiesWithCode(ctx, req.UserID, req.SysCode, vpnCookies); err != nil {
		return nil, err
	}
	return vpnCookies, nil
}
