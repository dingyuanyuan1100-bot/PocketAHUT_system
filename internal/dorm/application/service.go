package application

import (
	"context"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/internal/shared"
	sharedDomain "github.com/domye/campus/internal/shared/domain"
	dormDB "github.com/domye/campus/storage/database/dorm"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	dormDomain "github.com/domye/campus/internal/dorm/domain"
)

// DormGateway 晚寝系统 HTTP 接口，只负责单次请求，不包含 Token 管理和重试。
// Token 管理和 401 重试由 Service 层编排。
// ctx 贯穿所有方法，用于取消传播与超时控制。
type DormGateway interface {
	DormLogin(ctx context.Context, sysUserAccount string, password string) (*dormDomain.DormLoginResponse, error)
	DoSignedRequest(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error)
}

// TokenKeyRefresh 晚寝 token 在凭证缓存 cookies 中的 key。
const TokenKeyRefresh = "refresh_token"

// notBoundDorm 未绑定晚寝系统的统一文案。
const notBoundDorm = "未绑定晚寝系统"

// Service 宿舍领域服务
type Service struct {
	cfg         *config.Config
	dormGateway DormGateway
	recorder    shared.Recorder
	dormRepo    dormDB.DormRepoInterface
	dorm        *credential.BoundSystem
}

// loginDorm 惰性解析子系统账号密码并登录，返回新 token 凭证。
// 仅在缓存 miss 或 401 重试（确需登录）时调用，避免 cache hit 时的无用查表。
func loginDorm(ctx context.Context, gateway DormGateway, credResolver *credential.Resolver, userID string) (*client.CachedCredential, error) {
	username, pwd, err := credResolver.ResolveByUserID(ctx, userID, extSysUserCache.DormSysCode, notBoundDorm)
	if err != nil {
		return nil, err
	}
	loginResp, err := gateway.DormLogin(ctx, username, pwd)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeBindFailed, "登录失败", err)
	}
	return &client.CachedCredential{Cookies: map[string]string{TokenKeyRefresh: loginResp.RefreshToken}}, nil
}

// NewService 创建宿舍领域服务
func NewService(cfg *config.Config, gateway DormGateway, recorder shared.Recorder, dormRepo dormDB.DormRepoInterface, credResolver *credential.Resolver, sysCredRepo extSysUserCache.SysCredentialRepoInterface) *Service {
	// 凭证管理：token 为按 sysCode 存取的 refresh_token；登录仅在缓存 miss / force 时发生。
	sys := credential.NewBoundSystem(credResolver, extSysUserCache.TokenRepo{Inner: sysCredRepo},
		extSysUserCache.DormSysCode, notBoundDorm,
		func(ctx context.Context, userID string) (*client.CachedCredential, error) {
			return loginDorm(ctx, gateway, credResolver, userID)
		})
	return &Service{
		cfg:         cfg,
		dormGateway: gateway,
		recorder:    recorder,
		dormRepo:    dormRepo,
		dorm:        sys,
	}
}

// GetBuildings 获取楼栋列表（本地硬编码数据）
func (s *Service) GetBuildings(xiaoqu string) []sharedDomain.BuildingItem {
	return sharedDomain.GetBuildings(xiaoqu)
}

// ValidCampus 检查校区代码是否有效
func (s *Service) ValidCampus(xiaoqu string) bool {
	return sharedDomain.ValidCampus(xiaoqu)
}
