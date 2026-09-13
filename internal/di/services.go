package di

import (
	"time"

	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/shared"
	userDomain "github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/internal/vpncas"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/internal/vpncas/cas"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"

	"github.com/domye/campus/config"
	chaoxingApp "github.com/domye/campus/internal/chaoxing/application"
	dormApp "github.com/domye/campus/internal/dorm/application"
	electricityApp "github.com/domye/campus/internal/electricity/application"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	"github.com/domye/campus/internal/mail"
	networkApp "github.com/domye/campus/internal/network/application"
)

// SharedServices holds cross-module services constructed once.
type SharedServices struct {
	// Protocol-level services
	CredResolver *credential.Resolver
	CasClient    *cas.CasClient
	VpnCasSvc    *vpncasApp.Service

	// Business-level services (shared across modules)
	MailSvc        *mail.Service
	DormSvc        *dormApp.Service
	ElectricitySvc *electricityApp.Service
	JwxtSvc        *jwxtApp.Service
	ChaoxingSvc    *chaoxingApp.Service
	NetworkSvc     *networkApp.Service

	// Binders 外部系统绑定能力注册表（按 sysCode），供 user 模块的绑定协调器消费。
	Binders map[string]userDomain.SystemBinder
}

// BuildSharedServices constructs all cross-module services from repos.
//
//nolint:funlen // DI 装配清单：按依赖顺序逐层构造服务，拆成子函数会引入大量纯转发参数，反而更难跟踪依赖关系。
func BuildSharedServices(
	clientFactory *client.ClientFactory,
	credResolver *credential.Resolver,
	sysCredRepo extSysUserCache.SysCredentialRepoInterface,
	repos *Repositories,
	cfg *config.Config,
	verificationCodeTemplate []byte,
	recorder shared.Recorder,
) (*SharedServices, error) {
	proxyURL := cfg.Client.HTTPProxy

	// Protocol-level
	casClient := cas.NewCasClient(clientFactory.SharedTransport(), "https://cas.paas.ahut.edu.cn/cas/login")
	vpnCasSvc := vpncasApp.NewService(
		vpncas.NewVpnCasClient(clientFactory.SharedTransport(), proxyURL),
		casClient,
		credResolver,
		sysCredRepo,
	)
	jwxtAdapter := jwxtApp.NewJwxtAdapter(vpnCasSvc)
	jwxtAppAdapter := jwxtApp.NewJwxtAppAdapter(vpnCasSvc)
	drComAdapter := networkApp.NewDrComAdapter(vpnCasSvc)

	// Mail service
	mailSvc, err := mail.NewService(cfg, clientFactory.MailClient(), verificationCodeTemplate, repos.MailCache, repos.User)
	if err != nil {
		return nil, err
	}

	// Dorm service
	dormSvc := dormApp.NewService(cfg, clientFactory.NewDormClient(), recorder, repos.Dorm, credResolver, sysCredRepo)

	// Electricity service
	elecClient := clientFactory.NewElectricityClient(sysCredRepo, cfg.Electricity.Username, cfg.Electricity.Password)
	electricitySvc := electricityApp.NewService(&elecClient, repos.Dorm)

	// JWXT service
	jwxtSvc := jwxtApp.NewService(
		clientFactory.NewJwxtClient(),
		vpnCasSvc,
		jwxtAdapter,
		jwxtAppAdapter,
		credResolver,
		sysCredRepo,
		repos.JwxtCache,
		cfg.Client.JwxtVpnEnabled,
		recorder,
	)

	// Chaoxing service
	chaoxingSvc := chaoxingApp.NewService(
		clientFactory.NewChaoxingClient(time.Duration(cfg.Chaoxing.Timeout)*time.Second),
		sysCredRepo,
		credResolver,
		recorder,
	)

	// Network service
	networkSvc := networkApp.NewService(drComAdapter, credResolver, sysCredRepo)

	return &SharedServices{
		CredResolver:   credResolver,
		CasClient:      casClient,
		VpnCasSvc:      vpnCasSvc,
		MailSvc:        mailSvc,
		DormSvc:        dormSvc,
		ElectricitySvc: electricitySvc,
		JwxtSvc:        jwxtSvc,
		ChaoxingSvc:    chaoxingSvc,
		NetworkSvc:     networkSvc,
		Binders:        buildBinders(dormSvc, jwxtSvc, chaoxingSvc, vpnCasSvc),
	}, nil
}
