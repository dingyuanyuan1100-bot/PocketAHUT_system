package application

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	wiseDomain "github.com/domye/campus/internal/wise/domain"
	"github.com/domye/campus/pkg/apperror"
	wiseCache "github.com/domye/campus/storage/redis/wise"
)

const (
	// sessionTTL 88wise 会话缓存有效期（1 小时）。
	sessionTTL = 1 * time.Hour
)

// WiseGateway 88wise API 接口
// 并发语义：实现须支持并发调用
type WiseGateway interface {
	Login(ctx context.Context, portalURL, token string) (map[string]string, error)
	ScanPos(ctx context.Context, portalURL string, cookies map[string]string) (*wiseDomain.ScanPosResponse, error)
	GetQuote(ctx context.Context, siteID, posMode, num int, cookies map[string]string) (*wiseDomain.QuoteResponse, error)
	SelectPurse(ctx context.Context, siteID, purseNum int, cookies map[string]string) (*wiseDomain.PurseInfo, error)
	StartOrder(ctx context.Context, req *wiseDomain.StartOrderRequest, cookies map[string]string) (*wiseDomain.StartOrderResponse, error)
	CmdCtrlOrderPort(ctx context.Context, req *wiseDomain.CmdCtrlOrderPortRequest, cookies map[string]string) error
	QueryOrderList(ctx context.Context, cookies map[string]string) ([]wiseDomain.OrderListResponse, error)
}

// Service 88wise 支付服务
// 并发语义：会话缓存支持并发调用
type Service struct {
	client       WiseGateway
	sessionCache wiseCache.SessionCacheRepoInterface
}

// NewService 创建 88wise 服务
func NewService(client WiseGateway, sessionCache wiseCache.SessionCacheRepoInterface) *Service {
	return &Service{
		client:       client,
		sessionCache: sessionCache,
	}
}

// ---------- 公开接口 ----------

// DeviceInfo 设备信息 VO
type DeviceInfo struct {
	SiteName  string     `json:"siteName"`
	SiteID    int        `json:"siteID"`
	PosID     int        `json:"posID"`
	PosName   string     `json:"posName"`
	PosNum    int        `json:"posNum"`
	ModeName  string     `json:"modeName"`
	Online    bool       `json:"online"`
	SceneName string     `json:"sceneName"`
	Options   []OptionVO `json:"options"`
}

// OptionVO 计费选项 VO
type OptionVO struct {
	Index int     `json:"index"`
	Qty   int     `json:"qty"`
	Price float64 `json:"price"`
	Name  string  `json:"name"`
	Desc  string  `json:"desc"`
}

// ScanDevice 扫码识别设备
func (s *Service) ScanDevice(ctx context.Context, token, portalURL string) (*DeviceInfo, *apperror.AppError) {
	cookies, appErr := s.ensureSession(ctx, token, portalURL)
	if appErr != nil {
		return nil, appErr
	}
	scanResp, err := s.client.ScanPos(ctx, portalURL, cookies)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "识别设备失败", err)
	}

	quoteResp, err := s.client.GetQuote(ctx, scanResp.Site.ID, scanResp.Pos.Mode.ID, scanResp.Pos.QuoteNum, cookies)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "获取计费模板失败", err)
	}

	opts := make([]OptionVO, 0, len(quoteResp.Options))
	for _, o := range quoteResp.Options {
		if !o.Active {
			continue
		}
		opts = append(opts, OptionVO{
			Index: o.Index,
			Qty:   o.Qty,
			Price: o.Price,
			Name:  o.Name,
			Desc:  o.Desc,
		})
	}

	return &DeviceInfo{
		SiteName:  scanResp.Site.Name,
		SiteID:    scanResp.Site.ID,
		PosID:     scanResp.Pos.ID,
		PosName:   scanResp.Pos.Name,
		PosNum:    scanResp.Pos.Num,
		ModeName:  scanResp.Pos.Mode.Name,
		Online:    scanResp.Pos.Status.Online,
		SceneName: quoteResp.Scene.Name,
		Options:   opts,
	}, nil
}

// ensureSession 确保 88wise 会话有效，返回 cookies。
func (s *Service) ensureSession(ctx context.Context, token, portalURL string) (map[string]string, *apperror.AppError) {
	cacheKey := tokenCacheKey(token)
	if cookies, err := s.sessionCache.GetSession(ctx, cacheKey); err == nil && cookies != nil {
		return cookies, nil
	}

	cookies, err := s.client.Login(ctx, portalURL, token)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "建立88wise会话失败", err)
	}
	if err := s.sessionCache.SetSession(ctx, cacheKey, cookies, sessionTTL); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "缓存会话失败", err)
	}
	return cookies, nil
}

// BalanceVO 钱包余额 VO
type BalanceVO struct {
	PurseNum      int     `json:"purseNum"`
	Name          string  `json:"name"`
	Balance       float64 `json:"balance"`
	Subsidy       float64 `json:"subsidy"`
	BalanceLocked float64 `json:"balanceLocked"`
	StateName     string  `json:"stateName"`
}

// GetBalance 查询钱包余额
func (s *Service) GetBalance(ctx context.Context, token, portalURL, payType string) (*BalanceVO, *apperror.AppError) {
	cookies, appErr := s.ensureSession(ctx, token, portalURL)
	if appErr != nil {
		return nil, appErr
	}

	purse, err := s.client.SelectPurse(ctx, wiseDomain.DefaultSiteID, wiseDomain.DefaultPurseNum, cookies)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "获取余额失败", err)
	}
	return &BalanceVO{
		PurseNum:      purse.Num,
		Name:          purse.Name,
		Balance:       purse.Balance,
		Subsidy:       purse.Subsidy,
		BalanceLocked: purse.BalanceLocked,
		StateName:     purse.State.Name,
	}, nil
}

// PayRequest 发起支付请求
type PayRequest struct {
	PortalURL   string `json:"portalURL" binding:"required"`
	PosID       int    `json:"posID" binding:"required"`
	OptionIndex int    `json:"optionIndex"`
	PayType     string `json:"payType"` // ykt:一卡通, alipay:支付宝
}

// PayResult 支付结果
 type PayResult struct {
	Serial string `json:"serial"`
 }

// Pay 发起一卡通支付，返回订单号
func (s *Service) Pay(ctx context.Context, token string, req *PayRequest) (*PayResult, *apperror.AppError) {
	cookies, appErr := s.ensureSession(ctx, token, req.PortalURL)
	if appErr != nil {
		return nil, appErr
	}

	if _, err := s.client.SelectPurse(ctx, wiseDomain.DefaultSiteID, wiseDomain.DefaultPurseNum, cookies); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "选择钱包失败", err)
	}

	quote, err := s.client.GetQuote(ctx, wiseDomain.DefaultSiteID, wiseDomain.SingleRouteWaterMode, 1, cookies)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "获取计费选项失败", err)
	}
	var option *wiseDomain.QuoteOption
	for i := range quote.Options {
		if quote.Options[i].Index == req.OptionIndex && quote.Options[i].Active {
			option = &quote.Options[i]
			break
		}
	}
	if option == nil {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的计费选项")
	}

	payTypeCode := wiseDomain.PayTypeYKT
	if req.PayType == "alipay" {
		payTypeCode = wiseDomain.PayTypeAlipay
	}

	startReq := &wiseDomain.StartOrderRequest{
		Pos:         wiseDomain.StartOrderPos{ID: req.PosID},
		Option:      *option,
		OptionIndex: option.Index,
		Type:        payTypeCode,
		NToken:      "",
		PYPON:       false,
		WashSelect: wiseDomain.WashSelect{
			DetOptionIndex: -1,
			DetOption:      wiseDomain.WashOption{OrderMode: 0},
			DisOptionIndex: -1,
			DisOption:      wiseDomain.WashOption{OrderMode: 0},
		},
	}

	resp, err := s.client.StartOrder(ctx, startReq, cookies)
	if err != nil {
		wiseErr := &wiseDomain.WiseAPIError{}
		if errors.As(err, &wiseErr) {
			return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, wiseErr.Msg)
		}
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "发起支付失败", err)
	}
	return &PayResult{Serial: resp.Serial}, nil
}

// OrderVO 订单 VO
type OrderVO struct {
	Serial     string  `json:"serial"`
	CreateDate string  `json:"createDate"`
	SceneName  string  `json:"sceneName"`
	PosName    string  `json:"posName"`
	Prepay     float64 `json:"prepay"`
	ActualPay  float64 `json:"actualPay"`
	StateName  string  `json:"stateName"`
}

// CtrlOrderPort 控制设备端口（开始/暂停/结束）
func (s *Service) CtrlOrderPort(ctx context.Context, token, portalURL string, req *wiseDomain.CmdCtrlOrderPortRequest) *apperror.AppError {
	cookies, appErr := s.ensureSession(ctx, token, portalURL)
	if appErr != nil {
		return appErr
	}
	if err := s.client.CmdCtrlOrderPort(ctx, req, cookies); err != nil {
		return apperror.WrapAppError(apperror.ErrCodeUpstreamError, "控制端口失败", err)
	}
	return nil
}

// TodayOrders 查询当日订单
func (s *Service) TodayOrders(ctx context.Context, token, portalURL string) ([]OrderVO, *apperror.AppError) {
	cookies, appErr := s.ensureSession(ctx, token, portalURL)
	if appErr != nil {
		return nil, appErr
	}
	orders, err := s.client.QueryOrderList(ctx, cookies)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询订单失败", err)
	}

	result := make([]OrderVO, 0, len(orders))
	for _, o := range orders {
		result = append(result, OrderVO{
			Serial:     o.Serial,
			CreateDate: o.CreateDate,
			SceneName:  o.Scene.Name,
			PosName:    fmt.Sprintf("%d %s", o.Pos.ID, o.Pos.Name),
			Prepay:     o.Prepay,
			ActualPay:  o.ActualPay,
			StateName:  o.State.Name,
		})
	}
	return result, nil
}

// tokenCacheKey 将 JWT token 转为 SHA-256 哈希作为缓存 key，避免 key 过长。
func tokenCacheKey(token string) string {
	h := sha256.Sum256([]byte(token))
	return fmt.Sprintf("%x", h)
}
