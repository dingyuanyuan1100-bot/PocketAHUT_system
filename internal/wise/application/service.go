package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
	wiseDomain "github.com/domye/campus/internal/wise/domain"
	"github.com/domye/campus/pkg/apperror"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	wiseCache "github.com/domye/campus/storage/redis/wise"
)

const (
	// sessionTTL 88wise 会话缓存有效期，与 88wise 会话 cookie（User）有效期对齐（1 小时）。
	sessionTTL = 1 * time.Hour
	// portalTTL 重登录用 portal 的持久化时长，与会话有效期一致（1 小时）。
	portalTTL = 1 * time.Hour
	// casServiceURL CAS 回跳地址。
	casServiceURL = "https://superapp.paas.ahut.edu.cn/pages/tab/index/index"
)

// WiseGateway 88wise API 接口
// 并发语义：实现须支持并发调用
type WiseGateway interface {
	Login(ctx context.Context, portalURL, token string) (*wiseDomain.Session, error)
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
	casLoginer   client.CASLoginer
	credResolver *credential.Resolver
}

// NewService 创建 88wise 服务
func NewService(client WiseGateway, sessionCache wiseCache.SessionCacheRepoInterface, casLoginer client.CASLoginer, credResolver *credential.Resolver) *Service {
	return &Service{
		client:       client,
		sessionCache: sessionCache,
		casLoginer:   casLoginer,
		credResolver: credResolver,
	}
}

// ---------- 身份与会话管理 ----------
// 会话缓存 key 统一使用用户的校园账号（account）：88wise 会话归属于校园账号，而非 app 用户 id。
// 注意：不能使用 idToken 做 key——客户端未带 X-Id-Token 时每次请求都会 CAS 登录生成全新 token，导致缓存永远查不到。

// resolveAccount 解析用户绑定的校园账号与密码（会话缓存 key 用 account），不触发 CAS 登录。
func (s *Service) resolveAccount(ctx context.Context, userID string) (account, password string, appErr *apperror.AppError) {
	account, password, err := s.credResolver.ResolveByUserID(ctx, userID, extSysUserCache.VpnCasSysCode, "未绑定智慧校园账号")
	if err != nil {
		return "", "", apperror.AsAppError(err)
	}
	return account, password, nil
}

// resolveToken 解析建立 88wise 会话所需的 idToken：优先请求头，否则 CAS 登录（失败自动重试一次）。
// 仅在需要建立/重建会话时调用，避免每个业务请求都触发 CAS 登录而触发上游风控（对应"获取idToken失败"）。
func (s *Service) resolveToken(ctx context.Context, account, password, headerToken string) (string, *apperror.AppError) {
	if headerToken != "" {
		return headerToken, nil
	}
	token, err := s.loginByCASWithRetry(ctx, account, password)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "获取idToken失败", err)
	}
	return token, nil
}

// loginByCASWithRetry 获取 idToken；失败时自动重试一次。
// 重试针对偶发性上游失败（execution 过期、网络抖动等），与 DrCom 自动重登重试语义对齐；
// 最终失败仍向上返回错误，不做静默兜底。并发安全：无共享状态。
func (s *Service) loginByCASWithRetry(ctx context.Context, account, password string) (string, error) {
	token, err := s.casLoginer.LoginByCAS(ctx, account, password, casServiceURL)
	if err == nil {
		return token, nil
	}
	return s.casLoginer.LoginByCAS(ctx, account, password, casServiceURL)
}

// getSession 读取缓存会话，未命中返回 (nil, nil)。
func (s *Service) getSession(ctx context.Context, account string) (*wiseDomain.Session, error) {
	return s.sessionCache.GetSession(ctx, account)
}

// login 建立新会话并写入缓存（含持久化 portal，供后续过期重登录）。
func (s *Service) login(ctx context.Context, account, token, portalURL string) (*wiseDomain.Session, *apperror.AppError) {
	sess, err := s.client.Login(ctx, portalURL, token)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "建立88wise会话失败", err)
	}
	if err := s.sessionCache.SetSession(ctx, account, sess, sessionTTL); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "缓存会话失败", err)
	}
	if err := s.sessionCache.SetPortal(ctx, account, portalURL, portalTTL); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "缓存portal失败", err)
	}
	return sess, nil
}

// ensureSession 保证存在有效会话：缓存命中直接用（不触发 CAS 登录），
// 否则用缓存的 portal 自动重登录（此时才解析 idToken）；从未扫码（无缓存 portal）时返回「请先扫码建立会话」错误。
func (s *Service) ensureSession(ctx context.Context, account, password, headerToken string) (*wiseDomain.Session, *apperror.AppError) {
	if sess, err := s.getSession(ctx, account); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "读取会话缓存失败", err)
	} else if sess != nil {
		return sess, nil
	}

	portal, err := s.sessionCache.GetPortal(ctx, account)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "读取portal缓存失败", err)
	}
	if portal == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeUnauthorized, "请先扫码建立会话")
	}
	token, appErr := s.resolveToken(ctx, account, password, headerToken)
	if appErr != nil {
		return nil, appErr
	}
	return s.login(ctx, account, token, portal)
}

// ---------- 公开接口 ----------

// DeviceInfo 设备信息 VO
// 仅返回扫码识别的设备信息；计费选项/场景在发起支付时重新获取，避免扫码链路多余的上游调用。
type DeviceInfo struct {
	SiteName string `json:"siteName"`
	SiteID   int    `json:"siteID"`
	PosID    int    `json:"posID"`
	PosName  string `json:"posName"`
	PosNum   int    `json:"posNum"`
	ModeName string `json:"modeName"`
	Online   bool   `json:"online"`
}

// ScanDevice 扫码识别设备，是唯一需要 portal（扫码 URL）的入口，并负责建立/复用会话。
func (s *Service) ScanDevice(ctx context.Context, userID, headerToken, portalURL string) (*DeviceInfo, *apperror.AppError) {
	account, password, appErr := s.resolveAccount(ctx, userID)
	if appErr != nil {
		return nil, appErr
	}
	sess, err := s.getSession(ctx, account)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "读取会话缓存失败", err)
	}
	if sess == nil {
		// 无有效会话：用本次扫码的 portal 建立会话（此时才解析 idToken）
		token, appErr := s.resolveToken(ctx, account, password, headerToken)
		if appErr != nil {
			return nil, appErr
		}
		sess, appErr = s.login(ctx, account, token, portalURL)
		if appErr != nil {
			return nil, appErr
		}
	} else if err := s.sessionCache.SetPortal(ctx, account, portalURL, portalTTL); err != nil {
		// 会话可用：仅更新重登录 portal（用户可能换了设备）
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "缓存portal失败", err)
	}

	scanResp, err := s.client.ScanPos(ctx, portalURL, sess.Cookies)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "识别设备失败", err)
	}

	return &DeviceInfo{
		SiteName: scanResp.Site.Name,
		SiteID:   scanResp.Site.ID,
		PosID:    scanResp.Pos.ID,
		PosName:  scanResp.Pos.Name,
		PosNum:   scanResp.Pos.Num,
		ModeName: scanResp.Pos.Mode.Name,
		Online:   scanResp.Pos.Status.Online,
	}, nil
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

// GetBalance 查询钱包余额，站点/钱包号取自会话（无需 portal）。
func (s *Service) GetBalance(ctx context.Context, userID, headerToken string) (*BalanceVO, *apperror.AppError) {
	account, password, appErr := s.resolveAccount(ctx, userID)
	if appErr != nil {
		return nil, appErr
	}
	sess, appErr := s.ensureSession(ctx, account, password, headerToken)
	if appErr != nil {
		return nil, appErr
	}

	purse, err := s.client.SelectPurse(ctx, sess.SiteID, sess.PurseNum, sess.Cookies)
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
	PosID       int    `json:"posID" binding:"required"`
	OptionIndex int    `json:"optionIndex"`
	PayType     string `json:"payType"` // ykt:一卡通, alipay:支付宝
}

// PayResult 支付结果
type PayResult struct {
	Serial string `json:"serial"`
}

// Pay 发起一卡通支付，返回订单号。
func (s *Service) Pay(ctx context.Context, userID, headerToken string, req *PayRequest) (*PayResult, *apperror.AppError) {
	account, password, appErr := s.resolveAccount(ctx, userID)
	if appErr != nil {
		return nil, appErr
	}
	sess, appErr := s.ensureSession(ctx, account, password, headerToken)
	if appErr != nil {
		return nil, appErr
	}

	if _, err := s.client.SelectPurse(ctx, sess.SiteID, sess.PurseNum, sess.Cookies); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "选择钱包失败", err)
	}

	quote, err := s.client.GetQuote(ctx, sess.SiteID, wiseDomain.SingleRouteWaterMode, 1, sess.Cookies)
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

	resp, err := s.client.StartOrder(ctx, startReq, sess.Cookies)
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
func (s *Service) CtrlOrderPort(ctx context.Context, userID, headerToken string, req *wiseDomain.CmdCtrlOrderPortRequest) *apperror.AppError {
	account, password, appErr := s.resolveAccount(ctx, userID)
	if appErr != nil {
		return appErr
	}
	sess, appErr := s.ensureSession(ctx, account, password, headerToken)
	if appErr != nil {
		return appErr
	}
	if err := s.client.CmdCtrlOrderPort(ctx, req, sess.Cookies); err != nil {
		return apperror.WrapAppError(apperror.ErrCodeUpstreamError, "控制端口失败", err)
	}
	return nil
}

// TodayOrders 查询当日订单
func (s *Service) TodayOrders(ctx context.Context, userID, headerToken string) ([]OrderVO, *apperror.AppError) {
	account, password, appErr := s.resolveAccount(ctx, userID)
	if appErr != nil {
		return nil, appErr
	}
	sess, appErr := s.ensureSession(ctx, account, password, headerToken)
	if appErr != nil {
		return nil, appErr
	}
	orders, err := s.client.QueryOrderList(ctx, sess.Cookies)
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
