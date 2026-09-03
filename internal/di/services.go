package di

import (
	"time"

	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/internal/vpncas"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"

	dormApp "github.com/domye/campus/internal/dorm/application"
	electricityApp "github.com/domye/campus/internal/electricity/application"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	chaoxingApp "github.com/domye/campus/internal/chaoxing/application"
	networkApp "github.com/domye/campus/internal/network/application"
	"github.com/domye/campus/internal/mail"
	"github.com/domye/campus/config"
)

// SharedServices holds cross-module services constructed once.
type SharedServices struct {
	// Protocol-level services
	CredResolver   *credential.Resolver
	CasClient      *client.CasClient
	VpnCasSvc      *vpncasApp.Service
	JwxtAdapter    any // vpncasApp.JwxtAdapter
	JwxtAppAdapter any // vpncasApp.JwxtAppAdapter
	DrComAdapter   any // vpncasApp.DrComAdapter

	// Business-level services (shared across modules)
	MailSvc        *mail.Service
	DormSvc        *dormApp.Service
	ElectricitySvc *electricityApp.Service
	JwxtSvc        *jwxtApp.Service
	ChaoxingSvc    *chaoxingApp.Service
	NetworkSvc     *networkApp.Service
}

// BuildSharedServices constructs all cross-module services from repos.
func BuildSharedServices(
	clientFactory *client.ClientFactory,
	credResolver *credential.Resolver,
	sysCredRepo extSysUserCache.SysCredentialRepoInterface,
	repos *Repositories,
	cfg *config.Config,
	verificationCodeTemplate []byte,
) (*SharedServices, error) {
	proxyURL := cfg.Client.HTTPProxy

	// Protocol-level
	casClient := clientFactory.NewCasClient("https://cas.paas.ahut.edu.cn/cas/login")
	vpnCasSvc := vpncasApp.NewService(
		vpncas.NewVpnCasClient(clientFactory.SharedTransport(), proxyURL),
		casClient,
		credResolver,
		sysCredRepo,
	)
	jwxtAdapter := vpncasApp.NewJwxtAdapter(vpnCasSvc)
	jwxtAppAdapter := vpncasApp.NewJwxtAppAdapter(vpnCasSvc)
	drComAdapter := vpncasApp.NewDrComAdapter(vpnCasSvc)

	// Mail service
	mailSvc, err := mail.NewService(cfg, clientFactory.MailClient(), verificationCodeTemplate, repos.MailCache, repos.User)
	if err != nil {
		return nil, err
	}

	// Dorm service
	dormSvc := dormApp.NewService(cfg, clientFactory.NewDormClient(), nil, repos.Dorm, credResolver, sysCredRepo)

	// Electricity service
	elecClient := client.NewElectricityClient(clientFactory.SharedTransport(), sysCredRepo, proxyURL, cfg.Electricity.Username, cfg.Electricity.Password)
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
	)

	// Chaoxing service
	chaoxingSvc := chaoxingApp.NewService(
		clientFactory.NewChaoxingClient(time.Duration(cfg.Chaoxing.Timeout)*time.Second),
		sysCredRepo,
		credResolver,
	)

	// Network service
	networkSvc := networkApp.NewService(drComAdapter, credResolver, sysCredRepo)

	return &SharedServices{
		CredResolver:   credResolver,
		CasClient:      casClient,
		VpnCasSvc:      vpnCasSvc,
		JwxtAdapter:    jwxtAdapter,
		JwxtAppAdapter: jwxtAppAdapter,
		DrComAdapter:   drComAdapter,
		MailSvc:        mailSvc,
		DormSvc:        dormSvc,
		ElectricitySvc: electricitySvc,
		JwxtSvc:        jwxtSvc,
		ChaoxingSvc:    chaoxingSvc,
		NetworkSvc:     networkSvc,
	}, nil
}
