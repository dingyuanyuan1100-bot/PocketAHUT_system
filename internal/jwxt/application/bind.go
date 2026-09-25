package application

import (
	"context"
	"time"

	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
)

// ---------- 绑定 ----------

// finalizeBind 验证登录并缓存 session，不持久化密码（凭证由前端设备持有）。
// 首次绑定只写 Redis session cookie；密码不落库，消除集中存储风险。
func (s *Service) finalizeBind(ctx context.Context, userID, sysUserAccount, _ string, cookies map[string]string) (*JwxtBindResponse, error) {
	if err := s.sys.SaveCookies(ctx, userID, cookies); err != nil {
		logger.SysError("存储凭证失败: " + err.Error())
	}

	return &JwxtBindResponse{
		SysCode:  extSysUserCache.JwxtSysCode,
		Username: sysUserAccount,
		Message:  "登录成功",
		BindTime: time.Now().Unix(),
	}, nil
}

// BindJwxt 绑定教务系统
func (s *Service) BindJwxt(ctx context.Context, userID, sysUserAccount, password string) (*JwxtBindResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "请求已取消", err)
	}

	// 全局强制 VPN：只走 VPN 登录，未绑定 VPN 时明确报错，不直连兜底
	if s.forceVpn {
		cookies, err := s.vpnLogin(ctx, userID, sysUserAccount, password)
		if err != nil {
			return nil, err
		}
		return s.finalizeBind(ctx, userID, sysUserAccount, password, cookies)
	}

	// 如果已有 VPN 绑定，优先通过 VPN 登录；智慧校园未绑定或失败时兜底直连
	vpnCreds := credential.SystemCredsFromContext(ctx, extSysUserCache.VpnCasSysCode)
	if vpnCreds != nil {
		cookies, loginErr := s.vpnLogin(ctx, userID, sysUserAccount, password)
		if loginErr == nil {
			return s.finalizeBind(ctx, userID, sysUserAccount, password, cookies)
		}
		// VPN 登录失败（如密码过期/凭据无效），清除残留 VPN 凭据，避免下次优先重试
		if err := s.sysCredRepo.Delete(ctx, userID, extSysUserCache.VpnCasSysCode); err != nil {
			logger.SysError("清除残留 VPN 凭据失败: " + err.Error())
		}
	}
	// 智慧校园未绑定或 VPN 登录失败，尝试直连
	cookies, loginErr := s.jwxtClient.JwxtLogin(ctx, sysUserAccount, password)
	if loginErr != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeLoginFailed, "登录失败", loginErr)
	}
	return s.finalizeBind(ctx, userID, sysUserAccount, password, cookies)
}

// vpnLogin 通过 VPN adapter 完成登录（SSO 优先，表单回退）
func (s *Service) vpnLogin(ctx context.Context, userID, sysUserAccount, password string) (map[string]string, error) {
	if s.vpnAdapter == nil {
		return nil, apperror.NewAppError(apperror.ErrCodeInternal, "智慧校园服务未初始化")
	}
	vpnCreds := credential.SystemCredsFromContext(ctx, extSysUserCache.VpnCasSysCode)
	if vpnCreds == nil {
		return nil, apperror.NewAppError(apperror.ErrCodeNotBound, "智慧校园未绑定")
	}
	vpnUser, vpnPass := vpnCreds.Account, vpnCreds.Password
	return s.vpnAdapter.LoginVPN(ctx, userID, sysUserAccount, password, vpnUser, vpnPass)
}
