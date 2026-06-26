package model

import "time"

// CampusID 校区常量
const (
	CampusMain = 1 // 本部
	CampusEast = 2 // 东区
)

// CafeteriaID 食堂常量（食堂不用独立表，直接以 int 标识）
const (
	CafeOne   = 1  // 一食堂 — 本部
	CafeTwo   = 2  // 二食堂 — 本部
	CafeThree = 3  // 三食堂 — 本部
	CafeFour  = 4  // 四食堂 — 本部
	CafeSix   = 6  // 六食堂 — 东区
	CafeSeven = 7  // 七食堂 — 东区
	CafeEight1 = 81 // 八食堂一楼 — 东区
	CafeEight2 = 82 // 八食堂二楼 — 东区
	CafeNine1  = 91 // 九食堂一楼 — 东区
	CafeNine2  = 92 // 九食堂二楼 — 东区
	CafeEast   = 10 // 东苑 — 东区
	CafeWest1  = 111 // 西苑一楼 — 东区
	CafeWest2  = 112 // 西苑二楼 — 东区
	CafeFlavor = 12 // 风味食堂 — 东区
)

// CafeteriaNames 食堂名称映射
var CafeteriaNames = map[int]string{
	CafeOne:   "一食堂",
	CafeTwo:   "二食堂",
	CafeThree: "三食堂",
	CafeFour:  "四食堂",
	CafeSix:   "六食堂",
	CafeSeven: "七食堂",
	CafeEight1: "八食堂一楼",
	CafeEight2: "八食堂二楼",
	CafeNine1:  "九食堂一楼",
	CafeNine2:  "九食堂二楼",
	CafeEast:   "东苑",
	CafeWest1:  "西苑一楼",
	CafeWest2:  "西苑二楼",
	CafeFlavor: "风味食堂",
}

// CafeteriaCampus 食堂所属校区映射
var CafeteriaCampus = map[int]int{
	CafeOne: CampusMain, CafeTwo: CampusMain, CafeThree: CampusMain, CafeFour: CampusMain,
	CafeSix: CampusEast, CafeSeven: CampusEast,
	CafeEight1: CampusEast, CafeEight2: CampusEast,
	CafeNine1: CampusEast, CafeNine2: CampusEast,
	CafeEast: CampusEast,
	CafeWest1: CampusEast, CafeWest2: CampusEast,
	CafeFlavor: CampusEast,
}

// DishCategory 菜品分类
type DishCategory struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string    `json:"name" gorm:"size:32;not null;unique"`
	SortOrder int       `json:"sort_order" gorm:"not null;default:0"`
	CreatedAt time.Time `json:"created_at" gorm:"not null;autoCreateTime"`
}

// Window 窗口（食堂下的具体档口）
type Window struct {
	ID          int       `json:"id" gorm:"primaryKey;autoIncrement"`
	CafeteriaID int       `json:"cafeteria_id" gorm:"index;not null"`
	CampusID    int       `json:"campus_id" gorm:"index;not null"`
	Name        string    `json:"name" gorm:"size:64;not null"`
	Desc        *string   `json:"desc" gorm:"size:256"`
	Status      int       `json:"status" gorm:"not null;default:1"`
	CreatedAt   time.Time `json:"created_at" gorm:"not null;autoCreateTime"`
}

// Dish 菜品
type Dish struct {
	ID          int       `json:"id" gorm:"primaryKey;autoIncrement"`
	WindowID    int       `json:"window_id" gorm:"index;not null"`
	CategoryID  int       `json:"category_id" gorm:"index;not null"`
	Name        string    `json:"name" gorm:"size:128;not null"`
	Price       float64   `json:"price" gorm:"type:decimal(10,2);not null"`
	OriginPrice float64   `json:"origin_price" gorm:"type:decimal(10,2);not null;default:0"`
	Status      int       `json:"status" gorm:"not null;default:1"`
	Tags        *string   `json:"tags" gorm:"size:128"`
	CreatedAt   time.Time `json:"created_at" gorm:"not null;autoCreateTime"`
}

// Synonym 同义词映射
type Synonym struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Word      string    `json:"word" gorm:"size:64;index;not null"`
	Synonym   string    `json:"synonym" gorm:"size:64;not null"`
	CreatedAt time.Time `json:"created_at" gorm:"not null;autoCreateTime"`
}
