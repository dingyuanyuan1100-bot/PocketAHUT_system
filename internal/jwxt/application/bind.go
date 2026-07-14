package application

import (
	"context"
	"fmt"
	"time"

	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	"github.com/domye/campus/internal/jwxt/infrastructure/parser"
)

// ---------- 绑定 ----------

// BindJwxt 绑定教务系统
func (s *Service) BindJwxt(ctx context.Context, userID, sysUserAccount, password string) (*JwxtBindResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("请求已取消: %w", err)
	}

	var cookies map[string]string
	var loginErr error

	if s.vpnCasService != nil {
		cookies, loginErr = s.jwxtLoginViaVPN(ctx, sysUserAccount, password)
	} else {
		cookies, loginErr = s.jwxtClient.JwxtLogin(ctx, sysUserAccount, password)
	}
	if loginErr != nil {
		return nil, fmt.Errorf("登录失败: %w", loginErr)
	}

	// 保存 session 到 Redis
	if err := s.storeCookies(ctx, sysUserAccount, cookies); err != nil {
		return nil, fmt.Errorf("存储凭证失败: %w", err)
	}

	encryptedPwd, err := infrastructure.EncryptSysPassword(password)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}
	if err := s.extSysUserRepo.UpsertSysUser(ctx, userID, extSysUserCache.JwxtSysCode, sysUserAccount, encryptedPwd); err != nil {
		return nil, fmt.Errorf("保存绑定信息失败: %w", err)
	}

	return &JwxtBindResponse{
		SysCode:  extSysUserCache.JwxtSysCode,
		Username: sysUserAccount,
		Message:  "登录成功",
		BindTime: time.Now().Unix(),
	}, nil
}

