package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"time"

	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
	vpncasParser "github.com/domye/campus/internal/vpncas/infrastructure/parser"
	"github.com/domye/campus/pkg/apperror"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// VpnSessionManager 会话管理接口，供 jwxt 等消费方依赖（替代直接操作底层 Client）
type VpnSessionManager interface {
	// EnsureSession 确保有效 VPN 会话，返回 cookies（singleflight 防并发）
	EnsureSession(ctx context.Context, vpnUser, vpnPass string) (map[string]string, error)
	// SyncCookies 同步目标系统 cookie，自动处理 VPN 会话过期重登
	SyncCookies(ctx context.Context, vpnUser, vpnPass string, cookies map[string]string, host, scheme, path string) map[string]string
	// Proxy 通过 VPN 代理请求，遇登录页/session 过期自动重登重试（重试编排在 vpncas 内部）
	Proxy(ctx context.Context, req VpnProxyRequest) ([]byte, error)
	// LoginVPN 完成 VPN 侧登录（SSO 优先，表单回退），返回合并 cookies
	// password 为空时仅走 SSO，失败不回退表单（forceVpn 仅 VPN 绑定场景）
	LoginVPN(ctx context.Context, sysUserAccount, password string) (map[string]string, error)
	// LoginJwxtApp 通过 CAS SSO 自动登录 jwxtapp（本科生教务系统 H5），返回 HS512 JWT token
	// token 约 4 小时有效，业务接口通过 token header 认证
	LoginJwxtApp(ctx context.Context, vpnUser, vpnPass string) (string, error)
	// JwxtAppRequest 通过 VPN 代理访问 jwxtapp 业务 API（token header + form-urlencoded）
	// 401 时自动重登一次；path 为 /njwhd 后的路径（如 /student/termGPA）
	JwxtAppRequest(ctx context.Context, vpnUser, vpnPass, path string, params url.Values, token string) ([]byte, error)
	// LoginDrCom 自动认证登录 Dr.COM 校园网自助系统（CAS ticket → idToken → vTokenLogin），返回合并会话 cookies
	LoginDrCom(ctx context.Context, vpnUser, vpnPass string) (map[string]string, error)
	// DrComRequest 通过 VPN 代理访问 Dr.COM 业务 API，会话过期自动重登一次
	DrComRequest(ctx context.Context, vpnUser, vpnPass, method, path string, queryParams url.Values) ([]byte, error)
}

// VpnProxyRequest VPN 代理请求参数（含重登参数与业务侧过期判定）
type VpnProxyRequest struct {
	VpnUser  string
	VpnPass  string
	Method   string
	URL      string
	FormBody map[string]string
	Headers  map[string]string
	// 重登参数：session 过期时调用 LoginVPN(LoginAccount, LoginPassword)
	LoginAccount  string
	LoginPassword string
	// IsExpired 业务侧 session 过期判定；nil 表示仅检测 VPN 登录页
	IsExpired func([]byte) bool
}

// ---------- 内部：会话管理 ----------

// sessionTTL VPN 会话有效期（与 wengine VPN ticket 一致，约 4 小时）
const sessionTTL = 4 * time.Hour

// ---------- 内部：Redis 凭证管理 ----------

// loadCookiesWithCode 读取指定系统（sysCode）的凭证 cookies，含 TTL 过期校验。
// label 仅用于错误文案；供 VpnCasSysCode/DrComSysCode 等凭证共用。
func (s *Service) loadCookiesWithCode(ctx context.Context, account, sysCode, label string) (map[string]string, error) {
	cred, err := s.sysCredRepo.Get(ctx, account, sysCode)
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

func (s *Service) saveCookiesWithCode(ctx context.Context, account, sysCode string, cookies map[string]string) error {
	data, err := json.Marshal(cookies)
	if err != nil {
		return err
	}
	return s.sysCredRepo.Set(ctx, account, sysCode, string(data))
}

func (s *Service) loadCookies(ctx context.Context, account string) (map[string]string, error) {
	return s.loadCookiesWithCode(ctx, account, extSysUserCache.VpnCasSysCode, "智慧校园")
}

func (s *Service) saveCookies(ctx context.Context, account string, cookies map[string]string) error {
	return s.saveCookiesWithCode(ctx, account, extSysUserCache.VpnCasSysCode, cookies)
}

// ---------- 内部：会话管理 ----------

// EnsureSession 确保有效会话（singleflight 防并发），返回当前 cookies
// 供 VpnSessionManager 接口及包内各流程共用。
func (s *Service) EnsureSession(ctx context.Context, account, password string) (map[string]string, error) {
	v, err, _ := s.loginGroup.Do("login:"+account, func() (any, error) {
		cookies, err := s.loadCookies(ctx, account)
		if err == nil && vpncasParser.HasVpnTicket(cookies) {
			return cookies, nil
		}
		if err := s.Login(ctx, account, password); err != nil {
			return nil, fmt.Errorf("智慧校园登录失败: %w", err)
		}
		return s.loadCookies(ctx, account)
	})
	if err != nil {
		return nil, err
	}
	return v.(map[string]string), nil
}

// reLogin 强制重新登录（singleflight 防并发）
func (s *Service) reLogin(ctx context.Context, account, password string) error {
	_, err, _ := s.loginGroup.Do("relogin:"+account, func() (any, error) {
		return nil, s.Login(ctx, account, password)
	})
	return err
}

// freshCookies 强制重登后返回新 cookies（reLogin + 重读）。
// 支持并发调用（reLogin 经 singleflight 防并发）。
func (s *Service) freshCookies(ctx context.Context, account, password string) (map[string]string, error) {
	if err := s.reLogin(ctx, account, password); err != nil {
		return nil, err
	}
	return s.loadCookies(ctx, account)
}

// refreshCookies 重新登录后更新本地 cookies map
func (s *Service) refreshCookies(ctx context.Context, account, password string, cookies map[string]string) error {
	fresh, err := s.freshCookies(ctx, account, password)
	if err != nil {
		return err
	}
	maps.Copy(cookies, fresh)
	return nil
}

// resolveCreds 按 userID 查询 VPN 绑定凭证（解密密码）
// decryptVpnPassword 解密 VPN 绑定密码（AES-GCM,兼容存量明文）
func decryptVpnPassword(sysUser *extSysUserDB.SysUser) (string, *apperror.AppError) {
	return infrastructure.DecryptSysCredPassword(sysUser.Password)
}

func (s *Service) resolveCreds(ctx context.Context, userID string) (account, password string, err error) {
	sysUser, err := s.extSysUserRepo.GetSysUserByUserID(ctx, userID, extSysUserCache.VpnCasSysCode)
	if err != nil {
		return "", "", apperror.WrapAppError(apperror.ErrCodeNotBound, "智慧校园未绑定", err)
	}
	plainPwd, derr := decryptVpnPassword(sysUser)
	if derr != nil {
		return "", "", derr
	}
	return sysUser.Username, plainPwd, nil
}

// vpnCredsByUsername 按用户名查询 VPN 绑定凭证（解密密码，LoginVPN 使用）
func (s *Service) vpnCredsByUsername(ctx context.Context, sysUserAccount string) (vpnUser, vpnPass string, err error) {
	vpnUserRec, verr := s.extSysUserRepo.GetSysUserByUsername(ctx, sysUserAccount, extSysUserCache.VpnCasSysCode)
	if verr != nil {
		return "", "", apperror.WrapAppError(apperror.ErrCodeNotBound, "智慧校园未绑定", verr)
	}
	plainPwd, derr := decryptVpnPassword(vpnUserRec)
	if derr != nil {
		return "", "", derr
	}
	return vpnUserRec.Username, plainPwd, nil
}
