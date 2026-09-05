// Package composition owns the explicit production capability set.
package composition

import (
	"github.com/domye/campus/internal/calendar"
	"github.com/domye/campus/internal/campusmap"
	"github.com/domye/campus/internal/canteen"
	"github.com/domye/campus/internal/chaoxing"
	"github.com/domye/campus/internal/di"
	"github.com/domye/campus/internal/dorm"
	"github.com/domye/campus/internal/electricity"
	"github.com/domye/campus/internal/jwxt"
	"github.com/domye/campus/internal/laundry"
	"github.com/domye/campus/internal/library"
	"github.com/domye/campus/internal/network"
	"github.com/domye/campus/internal/news"
	"github.com/domye/campus/internal/notification"
	perfmetrics "github.com/domye/campus/internal/perf_metrics"
	"github.com/domye/campus/internal/schedule"
	"github.com/domye/campus/internal/status"
	"github.com/domye/campus/internal/user"
	"github.com/domye/campus/internal/wise"
)

// Modules is the production capability composition root. Adding a new DI
// module requires an explicit entry here; hidden init-time registration is not
// used.
func Modules() []di.Module {
	return []di.Module{
		calendar.Module{},
		campusmap.Module{},
		canteen.Module{},
		chaoxing.Module{},
		dorm.Module{},
		electricity.Module{},
		jwxt.Module{},
		laundry.Module{},
		library.Module{},
		network.Module{},
		news.Module{},
		notification.Module{},
		perfmetrics.Module{},
		schedule.Module{},
		status.Module{},
		user.Module{},
		wise.Module{},
	}
}

// Metadata returns the validated machine-readable production capability set.
func Metadata() ([]di.ModuleMetadata, error) {
	return di.ValidateModuleSet(Modules())
}
