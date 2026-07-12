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

// GetJwxtRankingProof 查询成绩排名证明（PDF 解析为结构化 JSON，缓存 4 小时）。
// 路由: /dzqd/cjpmzmdy.do?dyz=0
func (s *Service) GetJwxtRankingProof(ctx context.Context, userID string, dyz string) (*JwxtRankingProofResponse, error) {
	var cached JwxtRankingProofResponse
	if err := s.jwxtCacheRepo.GetRankingProof(ctx, userID, &cached); err == nil {
		return &cached, nil
	}

	body, err := s.JwxtRequestTimeout(ctx, userID, "GET", "dzqd/cjpmzmdy.do", map[string]string{"dyz": dyz}, 60*time.Second)
	if err != nil {
		return nil, fmt.Errorf("查询排名证明失败: %w", err)
	}

	text, err := parser.ExtractPDFText(body)
	if err != nil {
		return nil, fmt.Errorf("PDF 文本提取失败: %w", err)
	}

	result, err := parser.ParseRankingProof(text)
	if err != nil {
		return nil, fmt.Errorf("排名数据解析失败: %w", err)
	}

	_ = s.jwxtCacheRepo.SetRankingProof(ctx, userID, result, 4*time.Hour+infrastructure.AddRandomTimeShift(-1*time.Hour, 1*time.Hour))
	return result, nil
}
