package canteen

// 本文件定义校区、食堂的常量 ID 和名称映射。
// 这些映射是静态配置（与数据库无关），新增或重命名食堂时需同步更新此文件。
// 食堂的实际数据（窗口）存储在 windows 表中，通过 canteen_id 引用此处的常量。

// CampusID 校区常量
const (
	CampusMain = 1 // 本部
	CampusEast = 2 // 东区
)

// CanteenID 食堂常量（食堂不用独立表，直接以 int 标识）
const (
	CafeOne    = 1   // 一食堂 — 本部
	CafeTwo    = 2   // 二食堂 — 本部
	CafeThree  = 3   // 三食堂 — 本部
	CafeFour   = 4   // 四食堂 — 本部
	CafeSix    = 6   // 六食堂 — 东区
	CafeSeven  = 7   // 七食堂 — 东区
	CafeEight1 = 81  // 八食堂一楼 — 东区
	CafeEight2 = 82  // 八食堂二楼 — 东区
	CafeNine1  = 91  // 九食堂一楼 — 东区
	CafeNine2  = 92  // 九食堂二楼 — 东区
	CafeEast   = 10  // 东苑 — 东区
	CafeWest1  = 111 // 西苑一楼 — 东区
	CafeWest2  = 112 // 西苑二楼 — 东区
	CafeFlavor = 12  // 风味食堂 — 东区
)

// CanteenNames 食堂名称映射
var CanteenNames = map[int]string{
	CafeOne:    "一食堂",
	CafeTwo:    "二食堂",
	CafeThree:  "三食堂",
	CafeFour:   "四食堂",
	CafeSix:    "六食堂",
	CafeSeven:  "七食堂",
	CafeEight1: "八食堂一楼",
	CafeEight2: "八食堂二楼",
	CafeNine1:  "九食堂一楼",
	CafeNine2:  "九食堂二楼",
	CafeEast:   "东苑",
	CafeWest1:  "西苑一楼",
	CafeWest2:  "西苑二楼",
	CafeFlavor: "风味食堂",
}

// CampusNames 校区名称映射
var CampusNames = map[int]string{
	CampusMain: "本部",
	CampusEast: "东区",
}

// CanteenCampus 食堂所属校区映射
var CanteenCampus = map[int]int{
	CafeOne: CampusMain, CafeTwo: CampusMain, CafeThree: CampusMain, CafeFour: CampusMain,
	CafeSix: CampusEast, CafeSeven: CampusEast,
	CafeEight1: CampusEast, CafeEight2: CampusEast,
	CafeNine1: CampusEast, CafeNine2: CampusEast,
	CafeEast:  CampusEast,
	CafeWest1: CampusEast, CafeWest2: CampusEast,
	CafeFlavor: CampusEast,
}
