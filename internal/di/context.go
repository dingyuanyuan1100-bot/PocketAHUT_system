// Package di provides dependency injection container and module registration.
package di

import (
	"fmt"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/user/domain"
	electricityApp "github.com/domye/campus/internal/electricity/application"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	perfapp "github.com/domye/campus/internal/perf_metrics/application"
	"github.com/domye/campus/internal/shared/oplog"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/internal/vpncas/cas"
	"github.com/domye/campus/router"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

// Context holds shared resources constructed once and consumed by modules.
type Context struct {
	Redis         *redis.Client
	Config        *config.Config
	Shutdown      chan struct{}
	ClientFactory *client.ClientFactory
	Background    *BackgroundWorkers
	Templates     Templates
	Recorder      oplog.Recorder
	Repos         *Repositories
	PerfSvc       *perfapp.Service

	CredResolver *credential.Resolver
	CasClient    *cas.CasClient
	VpnCasSvc    *vpncasApp.Service
	JwxtSvc      *jwxtApp.Service
	ElectricitySvc *electricityApp.Service

	// binders 子系统绑定能力注册表：sysCode → binder。
	binders map[string]domain.SystemBinder
}

// ProvideBinder 登记子系统的绑定能力。各业务模块在 Register 中调用。
func (c *Context) ProvideBinder(sysCode string, binder domain.SystemBinder) {
	if c.binders == nil {
		c.binders = make(map[string]domain.SystemBinder)
	}
	c.binders[sysCode] = binder
}

// Binder 返回指定子系统的绑定能力，未登记时返回 nil。
func (c *Context) Binder(sysCode string) domain.SystemBinder {
	if c.binders == nil {
		return nil
	}
	return c.binders[sysCode]
}

// RequiredBinders 校验指定 sysCode 列表是否全部已登记，缺失时 panic。
func (c *Context) RequiredBinders(sysCodes ...string) {
	for _, code := range sysCodes {
		if c.Binder(code) == nil {
		panic(fmt.Sprintf("子系统 %q 的绑定能力未登记，模块顺序是否正确？", code))
		}
	}
}

// Binders 返回全部已登记的绑定能力（供 user 模块消费）。
func (c *Context) Binders() map[string]domain.SystemBinder {
	return c.binders
}

type Templates struct {
	VerificationCode []byte
	LowElectricity   []byte
	GradeUpdate      []byte
}

type Input struct {
	ClientFactory *client.ClientFactory
	Config        *config.Config
	Shutdown      chan struct{}
	Templates     Templates
	DB            *gorm.DB
	Redis         *redis.Client
	PerfSvc       *perfapp.Service
}

type Result struct {
	Registrants []router.Registrant
	Recorder    oplog.Recorder
	Background  *BackgroundWorkers
}

type Module interface {
	Register(ctx *Context) []router.Registrant
}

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
