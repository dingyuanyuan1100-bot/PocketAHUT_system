package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/apperror"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	"golang.org/x/sync/singleflight"
)

// Service VPN 网关业务层，负责会话管理、凭证持久化、请求重试等编排
type Service struct {
	vpnClient      *client.VpnCasClient
	loginGroup     singleflight.Group
	extSysUserRepo *extSysUserDB.ExtUserRepo
	sysCredRepo    *extSysUserCache.SysCredentialRepo
}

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

// EnsureSession 确保有效的 VPN 会话，返回当前 cookies（singleflight 防并发）
func (s *Service) EnsureSession(ctx context.Context, sysUserAccount, password string) (map[string]string, error) {
	return s.ensureSession(ctx, sysUserAccount, password)
}

// SyncCookies 针对目标系统执行 Cookie 同步，自动处理 VPN 会话过期并重试
func (s *Service) SyncCookies(ctx context.Context, sysUserAccount, password string, cookies map[string]string, host, scheme, path string) map[string]string {
	return s.cookieSyncWithCookies(ctx, sysUserAccount, password, cookies, host, scheme, path)
}

// Client 返回底层 HTTP 客户端（仅限 jwxt 等特定编排场景使用）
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
	return &vpncasDomain.VpnCasLoginResponse{Message: "VPN 绑定成功"}, nil
}

// ProxyRequest 通过 VPN 代理请求内部系统，遇会话过期自动重连
func (s *Service) ProxyRequest(ctx context.Context, system, userID, method, path string, queryParams, formBody, headers map[string]string) ([]byte, error) {
	info, ok := vpncasDomain.VpnHashMapping[system]
	if !ok {
		return nil, fmt.Errorf("未知的系统标识: %s", system)
	}

	sysUserAccount, password, err := s.resolveCreds(ctx, userID)
	if err != nil {
		return nil, err
	}

	cookies, err := s.ensureSession(ctx, sysUserAccount, password)
	if err != nil {
		return nil, fmt.Errorf("VPN 未登录: %w", err)
	}

	// Cookie 同步 + 代理请求（含过期自动重连）
	return s.requestWithSync(ctx, sysUserAccount, password, cookies, info, method, path, queryParams, formBody, headers)
}

// DownloadFile 通过 VPN 下载文件（用于图片转 base64 等）
func (s *Service) DownloadFile(ctx context.Context, fileURL, userID string) ([]byte, error) {
	account, password, err := s.resolveCreds(ctx, userID)
	if err != nil {
		return nil, err
	}
	cookies, err := s.ensureSession(ctx, account, password)
	if err != nil {
		return nil, fmt.Errorf("VPN 未登录: %w", err)
	}
	return s.proxyWithRelogin(ctx, account, password, cookies, "GET", fileURL, nil, nil)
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
	if err == nil && client.HasVpnTicket(cookies) {
		return cookies, nil
	}

	v, err, _ := s.loginGroup.Do("login:"+sysUserAccount, func() (any, error) {
		cookies, err := s.loadCookies(ctx, sysUserAccount)
		if err == nil && client.HasVpnTicket(cookies) {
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

// reLogin 强制重新登录（singleflight 防并发）
func (s *Service) reLogin(ctx context.Context, sysUserAccount, password string) error {
	_, err, _ := s.loginGroup.Do("relogin:"+sysUserAccount, func() (any, error) {
		return nil, s.Login(ctx, sysUserAccount, password)
	})
	return err
}

// ---------- 内部：Cookie 同步 ----------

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
		common.SysLog("[VPN] CookieSync 检测到登录页，重新登录")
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

// ---------- 内部：代理请求（含重试） ----------

// proxyWithRelogin 执行代理请求，遇登录页自动重登后重试一次
func (s *Service) proxyWithRelogin(ctx context.Context, sysUserAccount, password string, cookies map[string]string, method, vpnURL string, formBody, headers map[string]string) ([]byte, error) {
	body, err := s.vpnClient.ProxyRequest(ctx, method, vpnURL, cookies, formBody, headers)
	if err != nil {
		return nil, err
	}
	if !client.IsVpnLoginPage(body) {
		return body, nil
	}

	common.SysLog("[VPN] 代理请求检测到登录页，重新登录")
	if rerr := s.reLogin(ctx, sysUserAccount, password); rerr != nil {
		return nil, fmt.Errorf("重新登录失败: %w", rerr)
	}
	cookies, _ = s.loadCookies(ctx, sysUserAccount)
	body, err = s.vpnClient.ProxyRequest(ctx, method, vpnURL, cookies, formBody, headers)
	if err != nil {
		return nil, err
	}
	if client.IsVpnLoginPage(body) {
		return nil, errors.New("VPN 会话持续过期，请重新绑定")
	}
	return body, nil
}

// requestWithSync cookie 同步 + 代理请求（含过期自动重连），给 ProxyRequest 使用
func (s *Service) requestWithSync(ctx context.Context, sysUserAccount, password string, cookies map[string]string, info vpncasDomain.VpnSystemInfo, method, path string, queryParams, formBody, headers map[string]string) ([]byte, error) {
	if syncCookies := s.cookieSyncWithCookies(ctx, sysUserAccount, password, cookies, info.Host, info.Protocol, "/"); syncCookies != nil {
		for k, v := range syncCookies {
			cookies[k] = v
		}
	}
	vpnURL := buildVpnURL(info.Protocol, info.Hash, path, queryParams)
	return s.proxyWithRelogin(ctx, sysUserAccount, password, cookies, method, vpnURL, formBody, headers)
}

// ---------- 工具函数 ----------

func buildVpnURL(protocol, hash, path string, queryParams map[string]string) string {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	vpnURL := fmt.Sprintf("%s/%s/%s%s", client.VpnCasBaseURL, protocol, hash, path)
	if len(queryParams) > 0 {
		params := url.Values{}
		for k, v := range queryParams {
			params.Set(k, v)
		}
		vpnURL += "?" + params.Encode()
	}
	return vpnURL
}
