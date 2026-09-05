// Package di provides dependency injection container and module registration.
package di

import (
	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/client"
	perfapp "github.com/domye/campus/internal/perf_metrics/application"
	"github.com/domye/campus/internal/shared"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/router"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

// Context holds shared resources constructed once and consumed by modules.
type Context struct {
	DB            *gorm.DB
	Redis         *redis.Client
	Config        *config.Config
	Shutdown      chan struct{}
	SchedulerDone <-chan struct{}
	ClientFactory *client.ClientFactory
	Templates     Templates
	Logger        *logger.Logger
	Recorder      shared.Recorder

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
	Registrants   []router.Registrant
	Capabilities  []ModuleMetadata
	Recorder      shared.Recorder
	Logger        *logger.Logger
	SchedulerDone <-chan struct{}
}

// Module is one explicitly composed production capability. Metadata is part of
// the interface so a newly added module cannot compile without declaring its
// ownership/scope/effect boundary.
type Module interface {
	Metadata() ModuleMetadata
	Register(ctx *Context) []router.Registrant
}
