package domain

// 充值类型（对应平台 etype 参数）
const (
	ChargeTypeRoom = "room" // 房间（照明），平台 etype=""
	ChargeTypeAir  = "air"  // 空调，平台 etype="K"
)

// ElectricityRoomInfo 房间充值信息（GetIMS_AHUTService 成功响应）
// json tag 与平台原始字段对齐，勿改蛇形。
type ElectricityRoomInfo struct {
	RoomID    string  `json:"room_id"`
	AllAmp    float64 `json:"AllAmp"`    // 购电总量（度）
	UsedAmp   float64 `json:"UsedAmp"`   // 用电总量（度）
	RemainAmp float64 `json:"RemainAmp"` // 剩余电量（度）
}

// ElectricityRoomInfoResponse 房间充值信息响应
type ElectricityRoomInfoResponse struct {
	Code int                  `json:"Code"`
	Msg  string               `json:"Msg"`
	Data *ElectricityRoomInfo `json:"Data"`
}

func (r ElectricityRoomInfoResponse) GetCode() int { return r.Code }

// CreateIMSOrderResponse 创建订单响应
type CreateIMSOrderResponse struct {
	Code int    `json:"Code"`
	Msg  string `json:"Msg"`
	Data *struct {
		OrderNo string `json:"OrderNo"`
	} `json:"Data"`
}

func (r CreateIMSOrderResponse) GetCode() int { return r.Code }

// CreateChargeOrderResult 创建充值订单结果
type CreateChargeOrderResult struct {
	OrderNo      string  `json:"order_no"`       // 平台订单号
	WeChatPayURL string  `json:"wechat_pay_url"` // 微信 Native 支付链接（weixin://wxpay/bizpayurl?pr=...）
	Amount       float64 `json:"amount"`         // 支付金额（元）
}

// GetOrderStatusResponse 订单状态查询响应
type GetOrderStatusResponse struct {
	Code int    `json:"Code"`
	Msg  string `json:"Msg"`
	Data *struct {
		TradeState string `json:"TradeState"` // W=等待支付 S=支付成功
	} `json:"Data"`
}

func (r GetOrderStatusResponse) GetCode() int { return r.Code }

// ChargeOrderStatus 充值订单状态
type ChargeOrderStatus struct {
	OrderNo    string `json:"order_no"`
	TradeState string `json:"trade_state"` // W=等待支付 S=支付成功
	Paid       bool   `json:"paid"`
}

// PayHistoryDetailData 支付明细（PayHistoryDetailService 响应 Data）
type PayHistoryDetailData struct {
	PayWayName string  `json:"PayWayName"` // 支付方式名称（微信/支付宝）
	SpecName   string  `json:"SpecName"`   // 缴费人姓名
	TranAmt    float64 `json:"TranAmt"`    // 支付金额
	TranNo     string  `json:"TranNo"`     // 交易单号
	TranDate   string  `json:"TranDate"`   // 交易日期
	TranTitle  string  `json:"TranTitle"`  // 交易摘要
}

// PayHistoryDetailResponse 支付明细响应
type PayHistoryDetailResponse struct {
	Code int                   `json:"Code"`
	Msg  string                `json:"Msg"`
	Data *PayHistoryDetailData `json:"Data"`
}

func (r PayHistoryDetailResponse) GetCode() int { return r.Code }

// ChargeOrderDetail 充值订单支付明细
type ChargeOrderDetail struct {
	TranNo     string  `json:"tran_no"`
	PayWayName string  `json:"pay_way_name"`
	SpecName   string  `json:"spec_name"`
	TranAmt    float64 `json:"tran_amt"`
	TranDate   string  `json:"tran_date"`
	TranTitle  string  `json:"tran_title"`
	Paid       bool    `json:"paid"`
}
