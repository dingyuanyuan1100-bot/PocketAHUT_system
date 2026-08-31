package domain

// ---------- 业务常量 ----------

const (
	// OAuthType H5 OAuth 类型码（code2SessionH5 固定值）。
	OAuthType = 7
	// DefaultSiteID 默认站点 ID（安徽工业大学）。
	DefaultSiteID = 267
	// DefaultPurseNum 默认钱包编号（一卡通）。
	DefaultPurseNum = 2843
	// SingleRouteWaterMode 单路控水计费模式 ID。
	SingleRouteWaterMode = 1001
	// PayTypeYKT 一卡通支付类型码（startOrder.Type）。
	PayTypeYKT = 10
	// PayTypeAlipay 支付宝支付类型码（startOrder.Type，见 reqable 抓包：支付宝为 3）。
	PayTypeAlipay = 3

	// OrderActStart 开始/继续
	OrderActStart = 2
	// OrderActPause 暂停
	OrderActPause = 3
	// OrderActStop 结束
	OrderActStop = 4
)

// WiseAPIResponse 88wise 通用 API 响应
type WiseAPIResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"`
}

// WiseAPIError 88wise 业务错误（code != 0）
type WiseAPIError struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

func (e *WiseAPIError) Error() string {
	return e.Msg
}

// ---------- code2SessionH5 ----------

// Code2SessionRequest OAuth code 换 session 请求
type Code2SessionRequest struct {
	Type  int    `json:"Type"`
	Code  string `json:"Code"`
	State string `json:"State"`
}

// Code2SessionResponse OAuth code 换 session 响应
type Code2SessionResponse struct {
	Portal PortalInfo `json:"Portal"`
	User   UserInfo   `json:"User"`
}

// PortalInfo 门户信息
type PortalInfo struct {
	URL         string `json:"URL"`
	HasIndex    bool   `json:"HasIndex"`
	H5EmbedType int    `json:"H5EmbedType"`
}

// UserInfo 用户信息
type UserInfo struct {
	ID             int    `json:"ID"`
	Name           string `json:"Name"`
	OriginSiteID   int    `json:"OriginSiteID"`
	OriginPurseNum int    `json:"OriginPurseNum"`
}

// Session 已建立的 88wise 会话（登录产物）。
// 后续接口只需 Cookies + SiteID/PurseNum，PortalURL 仅用于会话过期后的自动重登录。
type Session struct {
	PortalURL string
	SiteID    int
	PurseNum  int
	Cookies   map[string]string
}

// ---------- scanPos ----------

// ScanPosRequest 扫码识别设备请求
type ScanPosRequest struct {
	URL string `json:"URL"`
}

// ScanPosResponse 扫码识别设备响应
type ScanPosResponse struct {
	Site     SiteInfo      `json:"Site"`
	Pos      PosInfo       `json:"Pos"`
	PosQuote *PosQuoteInfo `json:"PosQuote"`
}

// SiteInfo 站点信息
type SiteInfo struct {
	ID       int       `json:"ID"`
	Name     string    `json:"Name"`
	Mode     int       `json:"Mode"`
	Distance int       `json:"Distance"`
	GeoCity  GeoCity   `json:"GeoCity"`
	Channel  Channel   `json:"Channel"`
	Param    SiteParam `json:"Param"`
}

// GeoCity 地理城市
type GeoCity struct {
	Code string `json:"Code"`
	Name string `json:"Name"`
}

// Channel 渠道
type Channel struct {
	ID   int    `json:"ID"`
	Name string `json:"Name"`
}

// SiteParam 站点参数
type SiteParam struct {
	Wechat          PayChannelParam `json:"Wechat"`
	Alipay          AlipayParam     `json:"Alipay"`
	APP             PayChannelParam `json:"APP"`
	Purse           PurseParam      `json:"Purse"`
	Ykt             YktParam        `json:"Ykt"`
	Ykt596          any             `json:"Ykt596"`
	YktRecharge     any             `json:"YktRecharge"`
	Unionpay        any             `json:"Unionpay"`
	Bankabc         any             `json:"Bankabc"`
	PayeeSignModeID int             `json:"PayeeSignModeID"`
	PaySplitSerial  string          `json:"PaySplitSerial"`
	PosQRCodeTypeID int             `json:"PosQRCodeTypeID"`
}

// PayChannelParam 通用支付渠道参数
type PayChannelParam struct {
	PaySupport int `json:"PaySupport"`
}

// AlipayParam 支付宝参数（扩展）
type AlipayParam struct {
	PaySupport         int  `json:"PaySupport"`
	LoginOn            bool `json:"LoginOn"`
	PayOn              bool `json:"PayOn"`
	ZktPYPMarkeingOn   bool `json:"ZktPYPMarkeingOn"`
	ZktPYPClosedCircle int  `json:"ZktPYPClosedCircle"`
	ImageTextAdOn      bool `json:"ImageTextAdOn"`
	FeedsAdOn          bool `json:"FeedsAdOn"`
	ComAdOn            bool `json:"ComAdOn"`
	InterstitialAdOn   bool `json:"InterstitialAdOn"`
	RidingRiskSubsidy  int  `json:"RidingRiskSubsidy"`
	PYPAdOn            bool `json:"PYPAdOn"`
	PrivateAdOn        bool `json:"PrivateAdOn"`
}

// PurseParam 钱包参数
type PurseParam struct {
	PassExpiresDay     int `json:"PassExpiresDay"`
	CardDisabledByNum  int `json:"CardDisabledByNum"`
	OpenMiniProgramNum int `json:"OpenMiniProgramNum"`
}

// YktParam 一卡通参数
type YktParam struct {
	PayOn    bool   `json:"PayOn"`
	PermitID string `json:"PermitID"`
}

// PosInfo 设备信息
type PosInfo struct {
	ID           int            `json:"ID"`
	Num          int            `json:"Num"`
	Name         string         `json:"Name"`
	SiteID       int            `json:"SiteID"`
	Group        PosGroup       `json:"Group"`
	Mode         PosMode        `json:"Mode"`
	QuoteNum     int            `json:"QuoteNum"`
	ParamNum     int            `json:"ParamNum"`
	Active       bool           `json:"Active"`
	UnactiveDesc string         `json:"UnactiveDesc"`
	EmbedVersion string         `json:"EmbedVersion"`
	Status       PosStatus      `json:"Status"`
	BValue       string         `json:"BValue"`
	ReserveON    bool           `json:"ReserveON"`
	OpenModel    int            `json:"OpenModel"`
	OrderON      bool           `json:"OrderON"`
	OrderSerial  string         `json:"OrderSerial"`
	Param        map[string]any `json:"Param"`
	OperSN       string         `json:"OperSN"`
	EmbedType    int            `json:"EmbedType"`
	PypState     PypState       `json:"PypState"`
}

// PosGroup 设备组
type PosGroup struct {
	ID   int    `json:"ID"`
	Name string `json:"Name"`
}

// PosMode 设备模式
type PosMode struct {
	ID   int    `json:"ID"`
	Name string `json:"Name"`
}

// PosStatus 设备状态
type PosStatus struct {
	Online       bool       `json:"Online"`
	OnlineSignal int        `json:"OnlineSignal"`
	OrderCount   int        `json:"OrderCount"`
	Errors       []any      `json:"Errors"`
	NetSupported NetSupport `json:"NetSupported"`
	LoginDate    string     `json:"LoginDate"`
	Value        int        `json:"Value"`
	PortState    int        `json:"PortState"`
}

// NetSupport 网络支持
type NetSupport struct {
	ID   int    `json:"ID"`
	Name string `json:"Name"`
}

// PypState PYP 状态
type PypState struct {
	ID   int    `json:"ID"`
	Name string `json:"Name"`
}

// PosQuoteInfo 设备报价信息
type PosQuoteInfo struct {
	// 具体结构按需扩展
}

// ---------- quote (计费模板) ----------

// QuoteResponse 计费模板响应
type QuoteResponse struct {
	Num            int           `json:"Num"`
	PosMode        int           `json:"PosMode"`
	Scene          SceneInfo     `json:"Scene"`
	SubScene       SceneInfo     `json:"SubScene"`
	SceneAlipay    SceneInfo     `json:"SceneAlipay"`
	Name           string        `json:"Name"`
	Price          float64       `json:"Price"`
	Qty            int           `json:"Qty"`
	Active         bool          `json:"Active"`
	Notice         string        `json:"Notice"`
	ImageLib       ImageLib      `json:"ImageLib"`
	OrderMode      OrderMode     `json:"OrderMode"`
	PYPON          bool          `json:"PYPON"`
	ZktSignON      bool          `json:"ZktSignON"`
	AckPassON      bool          `json:"AckPassON"`
	CustomAmountON bool          `json:"CustomAmountON"`
	Options        []QuoteOption `json:"Options"`
	ShopHours      []any         `json:"ShopHours"`
	PosCount       int           `json:"PosCount"`
	OpenModel      int           `json:"OpenModel"`
	FreeAmount     float64       `json:"FreeAmount"`
}

// SceneInfo 场景信息
type SceneInfo struct {
	ID   int    `json:"ID"`
	Name string `json:"Name"`
}

// ImageLib 图库
type ImageLib struct {
	ID       int    `json:"ID"`
	Path     string `json:"Path"`
	ScrollON bool   `json:"ScrollON"`
}

// OrderMode 订单模式
type OrderMode struct {
	ID   int    `json:"ID"`
	Name string `json:"Name"`
}

// QuoteOption 计费选项
type QuoteOption struct {
	Qty       int     `json:"Qty"`
	Price     float64 `json:"Price"`
	Subsidy   float64 `json:"Subsidy"`
	Name      string  `json:"Name"`
	Desc      string  `json:"Desc"`
	Mins      int     `json:"Mins"`
	UserType  any     `json:"UserType"`
	Active    bool    `json:"Active"`
	Index     int     `json:"Index"`
	BeginTime string  `json:"BeginTime"`
	EndTime   string  `json:"EndTime"`
}

// ---------- purse select (钱包查询) ----------

// PurseInfo 钱包信息（purse select 响应）
type PurseInfo struct {
	SiteID        int      `json:"SiteID"`
	Num           int      `json:"Num"`
	Balance       float64  `json:"Balance"`
	Subsidy       float64  `json:"Subsidy"`
	BalanceLocked float64  `json:"BalanceLocked"`
	State         TypeInfo `json:"State"`
	Name          string   `json:"Name"`
}

// ---------- startOrder ----------

// StartOrderRequest 发起订单请求
type StartOrderRequest struct {
	Pos          StartOrderPos `json:"Pos"`
	Option       QuoteOption   `json:"Option"`
	OptionIndex  int           `json:"OptionIndex"`
	Type         int           `json:"Type"`
	NToken       string        `json:"NToken"`
	ConnStart    ConnStart     `json:"ConnStart"`
	ReserveON    bool          `json:"ReserveON"`
	BlePosState  BlePosState   `json:"BlePosState"`
	UserTicketID string        `json:"UserTicketID"`
	PYPON        bool          `json:"PYPON"`
	WashSelect   WashSelect    `json:"WashSelect"`
	FreeCleanON  bool          `json:"FreeCleanON"`
}

// StartOrderPos 发起订单时的设备信息
type StartOrderPos struct {
	ID int `json:"ID"`
}

// ConnStart 连接启动
type ConnStart struct {
	ID   int    `json:"ID"`
	Name string `json:"Name"`
}

// BlePosState BLE 设备状态
type BlePosState struct {
	BlePosON   bool `json:"BlePosON"`
	OrderCount int  `json:"OrderCount"`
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
	Serial     string   `json:"Serial"`
	SiteID     int      `json:"SiteID"`
	Scene      TypeInfo `json:"Scene"`
	Pos        OrderPos `json:"Pos"`
	CreateDate string   `json:"CreateDate"`
}

// ---------- cmdCtrlOrderPort ----------

// CmdCtrlOrderPortRequest 控制设备端口请求
type CmdCtrlOrderPortRequest struct {
	Serial    string `json:"Serial"`
	PortIndex int    `json:"PortIndex"`
	OrderAct  int    `json:"OrderAct"` // 2:开始, 3:暂停, 4:结束
}

// ---------- order list ----------

// OrderListResponse 订单列表响应
type OrderListResponse struct {
	CreateDate      string    `json:"CreateDate"`
	Serial          string    `json:"Serial"`
	Quote           float64   `json:"Quote"`
	AppType         TypeInfo  `json:"AppType"`
	TradeType       TypeInfo  `json:"TradeType"`
	TradeSubsidy    float64   `json:"TradeSubsidy"`
	TradeStatus     TypeInfo  `json:"TradeStatus"`
	State           TypeInfo  `json:"State"`
	Mode            int       `json:"Mode"`
	Pos             OrderPos  `json:"Pos"`
	Scene           TypeInfo  `json:"Scene"`
	Prepay          float64   `json:"Prepay"`
	PrepaySurplus   float64   `json:"PrepaySurplus"`
	ActualPay       float64   `json:"ActualPay"`
	ActualPayRefund float64   `json:"ActualPayRefund"`
	Used            OrderUsed `json:"Used"`
	TotalDiscount   float64   `json:"TotalDiscount"`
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

// OrderUsed 使用量
type OrderUsed struct {
	HallType   int     `json:"HallType"`
	UsedUnit   float64 `json:"UsedUnit"`
	UsedTime   float64 `json:"UsedTime"`
	UsedEnergy float64 `json:"UsedEnergy"`
}

// ---------- cmdQueryOrderList ----------

// CmdQueryOrderListResponse 设备当前订单查询响应
type CmdQueryOrderListResponse struct {
	// 具体结构按需扩展，当前返回空数组
}
