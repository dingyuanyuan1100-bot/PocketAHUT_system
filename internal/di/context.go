// Package di provides dependency injection container and module registration.
package di

import (
	"fmt"
	"sync"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
	electricityApp "github.com/domye/campus/internal/electricity/application"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	perfapp "github.com/domye/campus/internal/perf_metrics/application"
	"github.com/domye/campus/internal/shared/oplog"
	userDomain "github.com/domye/campus/internal/user/domain"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/internal/vpncas/cas"
	"github.com/domye/campus/router"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

// Context holds shared resources constructed once and consumed by modules.
// 持久化只以 Repos 形式暴露；模块不应持有裸 *gorm.DB 句柄。
//
// 跨模块能力以**类型化槽位**暴露：由提供方模块在自己的 Register 中填充，
// 消费方模块直接读取字段。依赖顺序由 composition.Modules() 保证——提供方必须
// 排在消费方之前；Init 在装配完成后校验全部槽位已填充，缺失即启动失败。
type Context struct {
	Redis         *redis.Client
	Config        *config.Config
	Shutdown      chan struct{}
	ClientFactory *client.ClientFactory

	// Background 后台循环退出登记表：模块启动长期循环时登记，关闭时由 main 统一等待。
	Background *BackgroundWorkers
	Templates  Templates
	Recorder   oplog.Recorder

	// Shared repos (constructed once, consumed by modules)
	Repos *Repositories

	// PerfSvc 性能监控服务（main 统一构造并启动 flush loop）
	PerfSvc *perfapp.Service

	// ---------- 跨模块能力槽位（提供方填充，消费方读取） ----------

	// CredResolver 凭证解析器：内核原语，无模块归属，装配前由 Init 就绪。
	CredResolver *credential.Resolver
	// CasClient / VpnCasSvc 协议内核，由 vpncas 模块填充。
	CasClient *cas.CasClient
	VpnCasSvc *vpncasApp.Service
	// 业务能力：生产模块填充，schedule 的调度器消费。
	JwxtSvc        *jwxtApp.Service
	ElectricitySvc *electricityApp.Service

	binderMu sync.RWMutex
	binders  map[string]userDomain.SystemBinder
}

// Templates holds embedded template bytes passed from main.
type Templates struct {
	VerificationCode []byte
	LowElectricity   []byte
	GradeUpdate      []byte
}

// Input to Init.
type Input struct {
	ClientFactory *client.ClientFactory
	Config        *config.Config
	Shutdown      chan struct{}
	Templates     Templates
	DB            *gorm.DB
	Redis         *redis.Client
	PerfSvc       *perfapp.Service
}

// Result of DI initialization.
type Result struct {
	Registrants []router.Registrant
	Recorder    oplog.Recorder
	Background  *BackgroundWorkers
}

// Module is one explicitly composed production capability.
type Module interface {
	Register(ctx *Context) []router.Registrant
}

// ProvideBinder 登记某外部系统的绑定能力（sysCode 为凭证命名空间取值）。
// 由具备绑定能力的模块在 Register 中调用。
func (c *Context) ProvideBinder(sysCode string, b userDomain.SystemBinder) {
	c.binderMu.Lock()
	defer c.binderMu.Unlock()
	if c.binders == nil {
		c.binders = make(map[string]userDomain.SystemBinder)
	}
	c.binders[sysCode] = b
}

// Binders 返回绑定能力注册表快照，并校验完整性。required 为消费方声明必需的 sysCode。
//
// 两个不变量在此单点校验（历史上都只能靠人肉同步）：
//   - 注册表 key 必须属于凭证命名空间——两套 sysCode 常量失配会导致
//     「绑定成功但解析不到（未绑定）」且无编译期保护；
//   - 必需系统缺提供方时立即报错，由组合根转为启动失败，而不是等到用户绑定时才失败。
func (c *Context) Binders(required ...string) (map[string]userDomain.SystemBinder, error) {
	c.binderMu.RLock()
	defer c.binderMu.RUnlock()

	known := make(map[string]struct{})
	for _, code := range extSysUserCache.AllSysCodes() {
		known[code] = struct{}{}
	}
	out := make(map[string]userDomain.SystemBinder, len(c.binders))
	for code, b := range c.binders {
		if _, ok := known[code]; !ok {
			return nil, fmt.Errorf("绑定能力 sysCode %q 不在凭证命名空间内", code)
		}
		out[code] = b
	}
	for _, code := range required {
		if _, ok := out[code]; !ok {
			return nil, fmt.Errorf("绑定能力未注册: %s", code)
		}
	}
	return out, nil
}

// missingSlots 返回尚未填充的跨模块能力槽位名。
func (c *Context) missingSlots() []string {
	slots := []struct {
		name string
		set  bool
	}{
		{"CasClient", c.CasClient != nil},
		{"VpnCasSvc", c.VpnCasSvc != nil},
		{"JwxtSvc", c.JwxtSvc != nil},
		{"ElectricitySvc", c.ElectricitySvc != nil},
	}
	var missing []string
	for _, s := range slots {
		if !s.set {
			missing = append(missing, s.name)
		}
	}
	return missing
}
