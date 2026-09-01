package domain

// ---------- 业务常量 ----------

const (
	OAuthType            = 7
	DefaultSiteID        = 267
	DefaultPurseNum      = 2843
	SingleRouteWaterMode = 1001
	PayTypeYKT           = 10
	PayTypeAlipay        = 3
	OrderActStart        = 2
	OrderActPause        = 3
	OrderActStop         = 4
)

// WiseAPIError 88wise 业务错误（code != 0）
type WiseAPIError struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

func (e *WiseAPIError) Error() string { return e.Msg }

// Session 已建立的 88wise 会话（登录产物）。
type Session struct {
	PortalURL string
	SiteID    int
	PurseNum  int
	Cookies   map[string]string
}

// ---------- API 类型（仅保留下游实际消费的字段） ----------

// Code2SessionRequest OAuth code 换 session 请求
type Code2SessionRequest struct {
	Type  int    `json:"Type"`
	Code  string `json:"Code"`
	State string `json:"State"`
}

// Code2SessionResponse OAuth code 换 session 响应
type Code2SessionResponse struct {
	Portal struct {
		URL string `json:"URL"`
	} `json:"Portal"`
	User struct {
		OriginSiteID   int `json:"OriginSiteID"`
		OriginPurseNum int `json:"OriginPurseNum"`
	} `json:"User"`
}

// ScanPosRequest 扫码识别设备请求
type ScanPosRequest struct {
	URL string `json:"URL"`
}

// ScanPosResponse 扫码识别设备响应
type ScanPosResponse struct {
	Site ScanSite `json:"Site"`
	Pos  ScanPos  `json:"Pos"`
}

// ScanSite 站点信息（下游仅用 ID + Name）
type ScanSite struct {
	ID   int    `json:"ID"`
	Name string `json:"Name"`
}

// ScanPos 设备信息（下游仅用 ID / Name / Num / Mode / Status.Online）
type ScanPos struct {
	ID     int            `json:"ID"`
	Num    int            `json:"Num"`
	Name   string         `json:"Name"`
	Mode   PosMode        `json:"Mode"`
	Status PosStatus      `json:"Status"`
	Param  map[string]any `json:"Param,omitempty"`
}

// PosMode 设备模式
type PosMode struct {
	ID   int    `json:"ID"`
	Name string `json:"Name"`
}

// PosStatus 设备状态（下游仅用 Online）
type PosStatus struct {
	Online bool `json:"Online"`
}

// QuoteResponse 计费模板响应（下游仅用 Options）
type QuoteResponse struct {
	Options []QuoteOption `json:"Options"`
}

// QuoteOption 计费选项
type QuoteOption struct {
	Qty       int     `json:"Qty"`
	Price     float64 `json:"Price"`
	Subsidy   float64 `json:"Subsidy"`
	Name      string  `json:"Name"`
	Desc      string  `json:"Desc"`
	Mins      int     `json:"Mins"`
	Active    bool    `json:"Active"`
	Index     int     `json:"Index"`
	BeginTime string  `json:"BeginTime"`
	EndTime   string  `json:"EndTime"`
}

// PurseInfo 钱包信息
type PurseInfo struct {
	Num           int      `json:"Num"`
	Balance       float64  `json:"Balance"`
	Subsidy       float64  `json:"Subsidy"`
	BalanceLocked float64  `json:"BalanceLocked"`
	Name          string   `json:"Name"`
	State         TypeInfo `json:"State"`
}

// StartOrderRequest 发起订单请求
type StartOrderRequest struct {
	Pos         StartOrderPos `json:"Pos"`
	Option      QuoteOption   `json:"Option"`
	OptionIndex int           `json:"OptionIndex"`
	Type        int           `json:"Type"`
	NToken      string        `json:"NToken"`
	PYPON       bool          `json:"PYPON"`
	WashSelect  WashSelect    `json:"WashSelect"`
}

// StartOrderPos 发起订单时的设备信息
type StartOrderPos struct {
	ID int `json:"ID"`
}

// WashSelect 洗浴选择
type WashSelect struct {
	DetOptionIndex int        `json:"DetOptionIndex"`
	DetOption      WashOption `json:"DetOption"`
	DisOptionIndex int        `json:"DisOptionIndex"`
	DisOption      WashOption `json:"DisOption"`
}

// WashOption 洗浴选项
type WashOption struct {
	OrderMode int     `json:"OrderMode"`
	Qty       int     `json:"Qty"`
	Price     float64 `json:"Price"`
	Subsidy   float64 `json:"Subsidy"`
	Name      string  `json:"Name"`
	Desc      string  `json:"Desc"`
	Mins      int     `json:"Mins"`
	Index     int     `json:"Index"`
	BeginTime string  `json:"BeginTime"`
	EndTime   string  `json:"EndTime"`
}

// StartOrderResponse 发起订单响应
type StartOrderResponse struct {
	Serial string `json:"Serial"`
}

// CmdCtrlOrderPortRequest 控制设备端口请求
type CmdCtrlOrderPortRequest struct {
	Serial    string `json:"Serial"`
	PortIndex int    `json:"PortIndex"`
	OrderAct  int    `json:"OrderAct"` // 2:开始, 3:暂停, 4:结束
}

// OrderListResponse 订单列表响应
type OrderListResponse struct {
	Serial     string   `json:"Serial"`
	CreateDate string   `json:"CreateDate"`
	Scene      TypeInfo `json:"Scene"`
	Pos        OrderPos `json:"Pos"`
	Prepay     float64  `json:"Prepay"`
	ActualPay  float64  `json:"ActualPay"`
	State      TypeInfo `json:"State"`
}

// TypeInfo 通用类型信息
type TypeInfo struct {
	ID   int    `json:"ID"`
	Name string `json:"Name"`
}

// OrderPos 订单设备
type OrderPos struct {
	ID   int    `json:"ID"`
	Name string `json:"Name"`
}
