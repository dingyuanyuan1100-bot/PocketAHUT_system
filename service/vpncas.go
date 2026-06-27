package service

import (
	"context"
	"fmt"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	"github.com/domye/campus/model"
	"github.com/domye/campus/types"
)

// VpnCasService VPN 网关业务层
type VpnCasService struct {
	client *client.VpnCasClient
}

// NewVpnCasService 创建 VPN 网关服务
func NewVpnCasService(c *client.VpnCasClient) VpnCasService {
	return VpnCasService{client: c}
}

// BindVpnCas 绑定 VPN CAS 账号（登录验证 + 保存凭证）
// 不缓存到共享 Redis，每个用户独立存储
func (s VpnCasService) BindVpnCas(ctx context.Context, userID, sysUserAccount, password string) (*types.VpnCasLoginResponse, error) {
	// 尝试登录验证账号
	if err := s.client.Login(ctx, sysUserAccount, password); err != nil {
		return nil, fmt.Errorf("VPN 登录失败: %w", err)
	}

	// 保存绑定信息到数据库（按用户独立存储）
	if err := model.UpsertSysUser(ctx, userID, common.VpnCasSysCode, sysUserAccount, password); err != nil {
		return nil, fmt.Errorf("保存绑定信息失败: %w", err)
	}

	return &types.VpnCasLoginResponse{
		Message: "VPN 绑定成功",
	}, nil
}
