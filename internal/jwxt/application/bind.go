package application

import (
	"context"
	"time"

	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// ---------- 绑定 ----------

// finalizeBind 保存教务系统绑定并返回响应
func (s *Service) finalizeBind(ctx context.Context, userID, sysUserAccount, password string, cookies map[string]string) (*JwxtBindResponse, error) {
	// 先写持久存储（MySQL），再写缓存（Redis）。
	// MySQL 成功后 Redis 失败不影响绑定，下次请求自动重新登录。
	if appErr := credential.SaveSysCredPassword(ctx, s.extSysUserRepo, userID, extSysUserCache.JwxtSysCode, sysUserAccount, password); appErr != nil {
		return nil, appErr
	}
	if err := s.credMgr.Save(ctx, sysUserAccount, &client.CachedCredential{Cookies: cookies}); err != nil {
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
		cookies, err := s.vpnLogin(ctx, sysUserAccount, password)
		if err != nil {
			return nil, err
		}
		return s.finalizeBind(ctx, userID, sysUserAccount, password, cookies)
	}

	// 如果已有 VPN 绑定，优先通过 VPN 登录；智慧校园未绑定或失败时兜底直连
	vpnAccount, _, vpnCredErr := credential.ResolveCredsByUsername(ctx, s.extSysUserRepo, sysUserAccount, extSysUserCache.VpnCasSysCode, "智慧校园未绑定")
	if vpnCredErr == nil {
		cookies, loginErr := s.vpnLogin(ctx, sysUserAccount, password)
		if loginErr == nil {
			return s.finalizeBind(ctx, userID, sysUserAccount, password, cookies)
		}
		// VPN 登录失败（如密码过期/凭据无效），清除残留 VPN 凭据，避免下次优先重试
		if err := s.sysCredRepo.Delete(ctx, vpnAccount, extSysUserCache.VpnCasSysCode); err != nil {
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
func (s *Service) vpnLogin(ctx context.Context, sysUserAccount, password string) (map[string]string, error) {
	if s.vpnAdapter == nil {
		return nil, apperror.NewAppError(apperror.ErrCodeInternal, "智慧校园服务未初始化")
	}
	vpnUser, vpnPass, err := credential.ResolveCredsByUsername(ctx, s.extSysUserRepo, sysUserAccount, extSysUserCache.VpnCasSysCode, "智慧校园未绑定")
	if err != nil {
		return nil, err
	}
	return s.vpnAdapter.LoginVPN(ctx, sysUserAccount, password, vpnUser, vpnPass)
}
