// Package di provides dependency injection container and module registration.
package di

import (
	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/client"
	perfapp "github.com/domye/campus/internal/perf_metrics/application"
	"github.com/domye/campus/internal/shared/oplog"
	"github.com/domye/campus/router"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

// Context holds shared resources constructed once and consumed by modules.
// 持久化只以 Repos 形式暴露；模块不应持有裸 *gorm.DB 句柄。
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

	// Shared services (constructed once, consumed by modules)
	Services *SharedServices

	// PerfSvc 性能监控服务（main 统一构造并启动 flush loop）
	PerfSvc *perfapp.Service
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
