// Package di provides dependency injection container and module registration.
package di

import (
	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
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
