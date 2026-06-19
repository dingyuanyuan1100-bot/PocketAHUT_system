package service

import (
	"context"
	"fmt"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	"github.com/domye/campus/model"
	"github.com/domye/campus/types"
)

// VpnCasGateway VPN 网关操作接口
// 其他系统可通过此接口使用 VPN 代理
type VpnCasGateway interface {
	Login(ctx context.Context, userID, username, password string) error
	CookieSync(ctx context.Context, userID, host, scheme, path string) (map[string]string, error)
	BuildVPNURL(system, internalPath string) (string, error)
	IsLoggedIn(ctx context.Context, userID string) bool
	EnsureLoggedIn(ctx context.Context, userID string) error
}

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
func (s VpnCasService) BindVpnCas(ctx context.Context, userID, username, password string) (*types.VpnCasLoginResponse, error) {
	// 尝试登录验证账号
	if err := s.client.Login(ctx, userID, username, password); err != nil {
		return nil, fmt.Errorf("VPN 登录失败: %w", err)
	}

	// 保存绑定信息到数据库（按用户独立存储）
	if err := model.UpsertSysUser(userID, common.VpnCasSysCode, username, password); err != nil {
		return nil, fmt.Errorf("保存绑定信息失败: %w", err)
	}

	return &types.VpnCasLoginResponse{
		Message: "VPN 绑定成功",
	}, nil
}

// CookieSync 同步内部系统 Cookie（基于指定用户）
func (s VpnCasService) CookieSync(ctx context.Context, userID string, req *types.VpnCasCookieSyncRequest) (*types.VpnCasCookieSyncResponse, error) {
	path := req.Path
	if path == "" {
		path = "/"
	}

	cookies, err := s.client.CookieSync(ctx, userID, req.Host, req.Scheme, path)
	if err != nil {
		return nil, fmt.Errorf("Cookie 同步失败: %w", err)
	}

	return &types.VpnCasCookieSyncResponse{
		Cookies: cookies,
	}, nil
}

// BuildURL 构建 VPN 代理 URL
func (s VpnCasService) BuildURL(req *types.VpnCasBuildURLRequest) (*types.VpnCasBuildURLResponse, error) {
	url, err := s.client.BuildVPNURL(req.System, req.Path)
	if err != nil {
		return nil, err
	}

	return &types.VpnCasBuildURLResponse{
		URL: url,
	}, nil
}

// GetClient 返回内部 VPNCAS 客户端，供其他服务直接调用
func (s VpnCasService) GetClient() *client.VpnCasClient {
	return s.client
}
