package application

import (
	"context"
	"time"

	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
	"github.com/domye/campus/pkg/apperror"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// ---------- 绑定 ----------

// finalizeBind 保存教务系统绑定并返回响应
func (s *Service) finalizeBind(ctx context.Context, userID, sysUserAccount, password string, cookies map[string]string) (*JwxtBindResponse, error) {
	if err := s.storeCookies(ctx, sysUserAccount, cookies); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "存储凭证失败", err)
	}

	encryptedPwd, err := infrastructure.EncryptSysPassword(password)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "密码加密失败", err)
	}
	if err := s.extSysUserRepo.UpsertSysUser(ctx, userID, extSysUserCache.JwxtSysCode, sysUserAccount, encryptedPwd); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "保存绑定信息失败", err)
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

	// 如果已有 VPN 绑定，优先通过 VPN 登录；VPN 未绑定或失败时兜底直连
	_, _, vpnCredErr := s.resolveVPNCreds(ctx, sysUserAccount)
	if vpnCredErr == nil {
		cookies, loginErr := s.jwxtLoginViaVPN(ctx, sysUserAccount, password)
		if loginErr == nil {
			return s.finalizeBind(ctx, userID, sysUserAccount, password, cookies)
		}
	}
	// VPN 未绑定或 VPN 登录失败，尝试直连
	cookies, loginErr := s.jwxtClient.JwxtLogin(ctx, sysUserAccount, password)
	if loginErr != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeLoginFailed, "登录失败", loginErr)
	}
	return s.finalizeBind(ctx, userID, sysUserAccount, password, cookies)
}
