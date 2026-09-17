// Package composition owns the explicit production capability set.
package composition

import (
	"github.com/domye/campus/internal/calendar"
	"github.com/domye/campus/internal/campusmap"
	"github.com/domye/campus/internal/canteen"
	"github.com/domye/campus/internal/chaoxing"
	"github.com/domye/campus/internal/di"
	"github.com/domye/campus/internal/dorm"
	dpaiModule "github.com/domye/campus/internal/dpai"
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
	"github.com/domye/campus/internal/vpncas"
	"github.com/domye/campus/internal/wise"
)

// Modules is the production capability composition root. Adding a new DI
// module requires an explicit entry here; hidden init-time registration is not
// used.
//
// **顺序是有语义的**：模块在自己的 Register 中填充 di.Context 的跨模块能力槽位，
// 消费方随后读取。同一分组内的顺序无所谓；跨分组必须「提供方在前」，
// 否则 Init 会因槽位未填充在启动期失败。
func Modules() []di.Module {
	return []di.Module{
		// 1. 协议内核：CasClient / VpnCasSvc，几乎所有外部系统模块都依赖。
		vpncas.Module{},

		// 2. 提供跨模块能力的模块：
		//    DormSvc / JwxtSvc / ChaoxingSvc 供 user 的绑定注册表，
		//    ElectricitySvc / JwxtSvc 供 schedule 的定时任务，
		//    CasClient 供 electricity。
		chaoxing.Module{},
		dorm.Module{},
		electricity.Module{},
		jwxt.Module{},

		// 3. 只依赖内核的业务模块。
		calendar.Module{},
		campusmap.Module{},
		canteen.Module{},
		dpaiModule.Module{},
		laundry.Module{},
		library.Module{},
		network.Module{},
		news.Module{},

		// 4. 消费方：必须排在上述提供方之后。
		schedule.Module{},
		user.Module{},

		// 5. 其余模块。
		notification.Module{},
		perfmetrics.Module{},
		status.Module{},
		wise.Module{},
	}
}
