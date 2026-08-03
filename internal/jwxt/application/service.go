package application

import (
	"context"

	"github.com/domye/campus/internal/client"
	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/pkg/apperror"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	jwxtCache "github.com/domye/campus/storage/redis/jwxt"
)

// JwxtGateway 教务系统 HTTP 接口，只负责单次请求，不包含会话管理
type JwxtGateway interface {
	JwxtLogin(ctx context.Context, sysUserAccount, password string) (map[string]string, error)
	DoRequest(ctx context.Context, cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error)
	Logout(ctx context.Context, cookies map[string]string) error
}

// Service 教务系统业务层，负责会话管理和请求编排
type Service struct {
	jwxtClient     JwxtGateway
	vpnCasService  vpncasApp.VpnSessionManager // nil 表示直连模式
	extSysUserRepo extSysUserDB.ExtUserRepoInterface
	sysCredRepo    extSysUserCache.SysCredentialRepoInterface
	jwxtCacheRepo  jwxtCache.JwxtCacheRepoInterface
	credMgr        *client.CredentialManager // 教务直连凭证管理（含 singleflight 合并登录）
	forceVpn       bool                      // 全局强制 VPN 代理（配置 jwxt_vpn_enabled）
}

// NewService 新建教务系统服务
// vpnCasService 为 nil 时走直连，非 nil 时走 VPN 代理；
// forceVpn 为 true 时忽略用户级 vpn_enabled 开关，强制走 VPN 代理。
func NewService(jwxtClient JwxtGateway, vpnCasService vpncasApp.VpnSessionManager, extSysUserRepo extSysUserDB.ExtUserRepoInterface, sysCredRepo extSysUserCache.SysCredentialRepoInterface, jwxtCacheRepo jwxtCache.JwxtCacheRepoInterface, forceVpn bool) *Service {
	// 凭证存储适配：token 为 JSON 序列化的 cookies map（与既有存储格式一致）。
	credMgr := client.NewCredentialManager(
		"jwxt",
		func(ctx context.Context, key string) (string, bool, error) {
			cred, err := sysCredRepo.Get(ctx, key, extSysUserCache.JwxtSysCode)
			if err != nil {
				return "", false, err
			}
			if cred == nil || cred.Token == "" {
				return "", false, nil
			}
			return cred.Token, true, nil
		},
		func(ctx context.Context, key, token string) error {
			return sysCredRepo.Set(ctx, key, extSysUserCache.JwxtSysCode, token)
		},
	)
	return &Service{
		jwxtClient:     jwxtClient,
		vpnCasService:  vpnCasService,
		extSysUserRepo: extSysUserRepo,
		sysCredRepo:    sysCredRepo,
		jwxtCacheRepo:  jwxtCacheRepo,
		credMgr:        credMgr,
		forceVpn:       forceVpn,
	}
}

// resolveJwxtCreds 根据用户ID获取教务系统绑定账号并解密密码
// 仅直连模式使用；forceVpn 模式走 resolveVpnByUserID + SSO，不依赖 jwxt 绑定
func (s *Service) resolveJwxtCreds(ctx context.Context, userID string) (sysUserAccount, password string, err error) {
	sysUser, err := s.extSysUserRepo.GetSysUserByUserID(ctx, userID, extSysUserCache.JwxtSysCode)
	if err != nil {
		return "", "", apperror.NewAppError(apperror.ErrCodeNotBound, "未绑定教务系统")
	}
	plainPwd, derr := infrastructure.DecryptSysPassword(sysUser.Password)
	if derr != nil {
		return "", "", apperror.WrapAppError(apperror.ErrCodeInternal, "密码解密失败", derr)
	}
	return sysUser.Username, plainPwd, nil
}

// resolveVpnByUserID 直接按 userID 查询 VPN 绑定凭证（forceVpn 模式下仅需一次查询，密码已解密）
func (s *Service) resolveVpnByUserID(ctx context.Context, userID string) (vpnUser, vpnPass string, err error) {
	vpn, verr := s.extSysUserRepo.GetSysUserByUserID(ctx, userID, extSysUserCache.VpnCasSysCode)
	if verr != nil {
		return "", "", apperror.WrapAppError(apperror.ErrCodeNotBound, "智慧校园未绑定", verr)
	}
	plainPwd, derr := infrastructure.DecryptSysPassword(vpn.Password)
	if derr != nil {
		return "", "", apperror.WrapAppError(apperror.ErrCodeInternal, "解密智慧校园密码失败", derr)
	}
	return vpn.Username, plainPwd, nil
}

// resolveVPNCreds 查找教务系统用户名对应的 VPN 凭证（密码已解密）
func (s *Service) resolveVPNCreds(ctx context.Context, sysUserAccount string) (string, string, error) {
	vpnUser, err := s.extSysUserRepo.GetSysUserByUsername(ctx, sysUserAccount, extSysUserCache.VpnCasSysCode)
	if err != nil {
		return "", "", apperror.WrapAppError(apperror.ErrCodeNotBound, "智慧校园未绑定", err)
	}
	plainPwd, derr := infrastructure.DecryptSysPassword(vpnUser.Password)
	if derr != nil {
		return "", "", apperror.WrapAppError(apperror.ErrCodeInternal, "解密智慧校园密码失败", derr)
	}
	return vpnUser.Username, plainPwd, nil
}

// isVpnEnabled 检查当前请求是否走 VPN 代理
// 全局配置 forceVpn=true 时强制 VPN；否则按用户级 vpn_enabled 开关。
func (s *Service) isVpnEnabled(ctx context.Context, userID string) bool {
	if s.vpnCasService == nil {
		return false
	}
	if s.forceVpn {
		return true
	}
	sysUser, err := s.extSysUserRepo.GetSysUserByUserID(ctx, userID, extSysUserCache.JwxtSysCode)
	if err != nil || sysUser.VpnEnabled == nil {
		return false
	}
	return *sysUser.VpnEnabled
}

// ---------- 通用请求入口 ----------

// JwxtRequest 通用请求（自动 session 管理 + 重试，VPN/直连自适应）
func (s *Service) JwxtRequest(ctx context.Context, userID, method, path string, params map[string]string) ([]byte, error) {
	if s.isVpnEnabled(ctx, userID) {
		return s.jwxtRequestViaVPN(ctx, userID, method, path, params)
	}
	return s.jwxtRequestDirect(ctx, userID, method, path, params)
}
