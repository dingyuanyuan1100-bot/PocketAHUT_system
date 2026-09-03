package application

import (
	"context"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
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

// Service 宿舍领域服务
type Service struct {
	cfg          *config.Config
	dormGateway  DormGateway
	recorder     shared.Recorder
	dormRepo     dormDB.DormRepoInterface
	credResolver *credential.Resolver
	credMgr      *client.CredentialManager
}

// NewService 创建宿舍领域服务
func NewService(cfg *config.Config, gateway DormGateway, recorder shared.Recorder, dormRepo dormDB.DormRepoInterface, credResolver *credential.Resolver, sysCredRepo extSysUserCache.SysCredentialRepoInterface) *Service {
	credMgr := client.NewSysCredentialManager(extSysUserCache.DormSysCode, extSysUserCache.TokenRepo{Inner: sysCredRepo})
	return &Service{
		cfg:          cfg,
		dormGateway:  gateway,
		recorder:     recorder,
		dormRepo:     dormRepo,
		credResolver: credResolver,
		credMgr:      credMgr,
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
