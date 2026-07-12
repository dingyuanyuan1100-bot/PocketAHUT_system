package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	"golang.org/x/sync/singleflight"
	"github.com/domye/campus/pkg/apperror"
)

// Service VPN 网关业务层，负责会话管理、凭证持久化、请求重试等编排
type Service struct {
	vpnClient      *client.VpnCasClient
	loginGroup     singleflight.Group
	extSysUserRepo *extSysUserDB.ExtUserRepo
	sysCredRepo    *extSysUserCache.SysCredentialRepo
}

// NewService 创建 VPN 网关服务
func NewService(c *client.VpnCasClient, extSysUserRepo *extSysUserDB.ExtUserRepo, sysCredRepo *extSysUserCache.SysCredentialRepo) *Service {
	return &Service{
		vpnClient:      c,
		extSysUserRepo: extSysUserRepo,
		sysCredRepo:    sysCredRepo,
	}
}

// ---------- 公开方法 ----------

// Login 执行 VPN CAS 登录并将 cookies 持久化到 Redis
func (s *Service) Login(ctx context.Context, sysUserAccount, password string) error {
	cookies, err := s.vpnClient.LoginFlow(ctx, sysUserAccount, password)
	if err != nil {
		return err
	}
	return s.saveCookies(ctx, sysUserAccount, cookies)
}

// EnsureSession 确保有效的 VPN 会话（含 singleflight 防并发），返回当前 cookies
func (s *Service) EnsureSession(ctx context.Context, sysUserAccount, password string) (map[string]string, error) {
	return s.ensureSession(ctx, sysUserAccount, password)
}

// SyncCookies 针对目标系统执行 Cookie 同步，自动处理 VPN 会话过期并重试
func (s *Service) SyncCookies(ctx context.Context, sysUserAccount, password string, cookies map[string]string, host, scheme, path string) map[string]string {
	return s.cookieSyncWithCookies(ctx, sysUserAccount, password, cookies, host, scheme, path)
}

// Client 返回底层 HTTP 客户端（仅限特定编排场景使用）
func (s *Service) Client() *client.VpnCasClient {
	return s.vpnClient
}

// Bind 绑定 VPN CAS 账号（登录验证 + 保存凭证）
func (s *Service) Bind(ctx context.Context, userID, sysUserAccount, password string) (*vpncasDomain.VpnCasLoginResponse, *apperror.AppError) {
	if err := s.Login(ctx, sysUserAccount, password); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeBindFailed, "VPN 登录失败", err)
	}
	if err := s.extSysUserRepo.UpsertSysUser(ctx, userID, extSysUserCache.VpnCasSysCode, sysUserAccount, password); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "保存绑定信息失败", err)
	}
	return &vpncasDomain.VpnCasLoginResponse{
		Message: "VPN 绑定成功",
	}, nil
}

// ---------- 内部：凭证解析 ----------

func (s *Service) resolveCreds(ctx context.Context, userID string) (sysUserAccount, password string, err error) {
	sysUser, err := s.extSysUserRepo.GetSysUserByUserID(ctx, userID, extSysUserCache.VpnCasSysCode)
	if err != nil {
		return "", "", fmt.Errorf("未绑定 VPN 账号")
	}
	return sysUser.Username, sysUser.Password, nil
}

// ---------- 内部：Redis 凭证管理 ----------

func (s *Service) loadCookies(ctx context.Context, sysUserAccount string) (map[string]string, error) {
	cred, err := s.sysCredRepo.Get(ctx, sysUserAccount, extSysUserCache.VpnCasSysCode)
	if err != nil {
		return nil, err
	}
	if cred == nil || cred.Token == "" {
		return nil, errors.New("无 VPN 凭证")
	}
	var cookies map[string]string
	if err := json.Unmarshal([]byte(cred.Token), &cookies); err != nil {
		return nil, fmt.Errorf("解析 VPN 凭证失败: %w", err)
	}
	return cookies, nil
}

func (s *Service) saveCookies(ctx context.Context, sysUserAccount string, cookies map[string]string) error {
	data, err := json.Marshal(cookies)
	if err != nil {
		return err
	}
	return s.sysCredRepo.Set(ctx, sysUserAccount, extSysUserCache.VpnCasSysCode, string(data))
}

// ---------- 内部：会话管理 ----------

func (s *Service) ensureSession(ctx context.Context, sysUserAccount, password string) (map[string]string, error) {
	cookies, err := s.loadCookies(ctx, sysUserAccount)
	if err == nil && hasVpnTicket(cookies) {
		return cookies, nil
	}

	v, err, _ := s.loginGroup.Do("login:"+sysUserAccount, func() (any, error) {
		cookies, err := s.loadCookies(ctx, sysUserAccount)
		if err == nil && hasVpnTicket(cookies) {
			return cookies, nil
		}
		if err := s.Login(ctx, sysUserAccount, password); err != nil {
			return nil, fmt.Errorf("VPN 登录失败: %w", err)
		}
		cookies, err = s.loadCookies(ctx, sysUserAccount)
		if err != nil {
			return nil, fmt.Errorf("登录后读取凭证失败: %w", err)
		}
		return cookies, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(map[string]string), nil
}

func (s *Service) reLogin(ctx context.Context, sysUserAccount, password string) error {
	_, err, _ := s.loginGroup.Do("relogin:"+sysUserAccount, func() (any, error) {
		return nil, s.Login(ctx, sysUserAccount, password)
	})
	return err
}

// ---------- 内部：Cookie 同步编排 ----------

func (s *Service) cookieSyncWithCookies(ctx context.Context, sysUserAccount, password string, cookies map[string]string, host, scheme, path string) map[string]string {
	if _, ok := cookies["wrdvpn_upstream_ip"]; !ok {
		cookies["wrdvpn_upstream_ip"] = "10.83.0.3"
	}

	s.vpnClient.TriggerSession(ctx, cookies, host, scheme)

	body, err := s.vpnClient.CookieSyncRequest(ctx, cookies, host, scheme, path)
	if err != nil {
		common.SysLog(fmt.Sprintf("[VPN] Cookie 同步请求失败: %v", err))
		return nil
	}

	if client.IsVpnLoginPage(body) {
		common.SysLog("[VPN] CookieSync 检测到登录页，触发重新登录")
		if rerr := s.reLogin(ctx, sysUserAccount, password); rerr != nil {
			common.SysLog(fmt.Sprintf("[VPN] 重新登录失败: %v", rerr))
			return nil
		}
		if newCookies, cerr := s.loadCookies(ctx, sysUserAccount); cerr == nil {
			for k, v := range newCookies {
				cookies[k] = v
			}
		}
		body, err = s.vpnClient.CookieSyncRequest(ctx, cookies, host, scheme, path)
		if err != nil || client.IsVpnLoginPage(body) {
			return nil
		}
	}

	result := client.ParseCookieSyncResponse(body)
	if len(result) > 0 {
		for k, v := range result {
			cookies[k] = v
		}
		_ = s.saveCookies(ctx, sysUserAccount, cookies)
	}
	return result
}

// ---------- 工具函数 ----------

func hasVpnTicket(cookies map[string]string) bool {
	for name := range cookies {
		if strings.Contains(name, "wengine_vpn_ticket") {
			return true
		}
	}
	return false
}
