package application

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/vpncas/cas"
	wiseDomain "github.com/domye/campus/internal/wise/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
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
//
//nolint:dupl // 与 service_test.go 的 stub 字段列表天然同构（同一接口契约的两种表达），非重复逻辑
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
// 并发语义：会话缓存和凭证缓存支持并发调用
type Service struct {
	client       WiseGateway
	sessionCache wiseCache.SessionCacheRepoInterface
	sysCredRepo  extSysUserCache.SysCredentialRepoInterface
	casLoginer   cas.CASLoginer
}

// NewService 创建 88wise 服务
func NewService(client WiseGateway, sessionCache wiseCache.SessionCacheRepoInterface, sysCredRepo extSysUserCache.SysCredentialRepoInterface, casLoginer cas.CASLoginer) *Service {
	return &Service{
		client:       client,
		sessionCache: sessionCache,
		sysCredRepo:  sysCredRepo,
		casLoginer:   casLoginer,
	}
}

// ---------- 身份与会话管理 ----------

// identity 用户身份上下文：校园账号 + 密码，作为 CAS 登录凭证。
type identity struct {
	account  string
	password string
}

// resolveIdentity 解析用户绑定的校园账号与密码（不触发 CAS 登录）。
// context 中无凭证时返回空身份（前端未发送凭证，后端 Redis 缓存有效时可直接使用缓存的 idToken）。
func (s *Service) resolveIdentity(ctx context.Context) (*identity, *apperror.AppError) {
	creds := credential.SystemCredsFromContext(ctx, extSysUserCache.VpnCasSysCode)
	if creds == nil {
		return &identity{}, nil
	}
	return &identity{account: creds.Account, password: creds.Password}, nil
}

// resolveToken 解析建立 88wise 会话所需的 idToken：优先请求头，其次缓存，最后 CAS 登录（失败自动重试一次）。
// 仅在需要建立/重建会话时调用，避免每个业务请求都触发 CAS 登录而触发上游风控。
func (s *Service) resolveToken(ctx context.Context, id *identity, userID, headerToken string) (string, *apperror.AppError) {
	if headerToken != "" {
		// 持久化请求头 idToken，供后续无请求头请求复用，降低 CAS 登录频率
		if err := s.sysCredRepo.Set(ctx, userID, extSysUserCache.WiseSysCode, headerToken); err != nil {
			return "", apperror.WrapAppError(apperror.ErrCodeInternal, "缓存88wise idToken失败", err)
		}
		return headerToken, nil
	}
	// 尝试从 SysCredentialRepo 读取缓存 token
	if cred, err := s.sysCredRepo.Get(ctx, userID, extSysUserCache.WiseSysCode); err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeInternal, "读取凭证缓存失败", err)
	} else if cred != nil && cred.Token != "" {
		return cred.Token, nil
	}
	// 缓存 miss 且无凭证：返回 NOT_BOUND
	if id.account == "" {
		return "", apperror.NewAppError(apperror.ErrCodeNotBound, "智慧校园凭证缺失，请重新绑定")
	}
	token, err := s.loginByCASWithRetry(ctx, id.account, id.password)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "获取idToken失败", err)
	}
	// 缓存 token 到 SysCredentialRepo
	if err := s.sysCredRepo.Set(ctx, userID, extSysUserCache.WiseSysCode, token); err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeInternal, "缓存凭证失败", err)
	}
	return token, nil
}

// loginByCASWithRetry 获取 idToken；失败时自动重试一次。
// 并发安全：无共享状态。
func (s *Service) loginByCASWithRetry(ctx context.Context, account, password string) (string, error) {
	token, err := s.casLoginer.LoginByCAS(ctx, account, password, casServiceURL)
	if err == nil {
		return token, nil
	}
	return s.casLoginer.LoginByCAS(ctx, account, password, casServiceURL)
}

// getSession 读取缓存会话，未命中返回 (nil, nil)。
func (s *Service) getSession(ctx context.Context, userID string) (*wiseDomain.Session, error) {
	return s.sessionCache.GetSession(ctx, userID)
}

// login 建立新会话并写入缓存（含持久化 portal，供后续过期重登录）。
func (s *Service) login(ctx context.Context, userID, token, portalURL string) (*wiseDomain.Session, *apperror.AppError) {
	sess, err := s.client.Login(ctx, portalURL, token)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "建立88wise会话失败", err)
	}
	if err := s.sessionCache.SetSession(ctx, userID, sess, sessionTTL); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "缓存会话失败", err)
	}
	if err := s.sessionCache.SetPortal(ctx, userID, portalURL, portalTTL); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "缓存portal失败", err)
	}
	return sess, nil
}

// ensureSession 保证存在有效会话：缓存命中直接用，否则用缓存的 portal 自动重登录；
// 从未扫码（无缓存 portal）时返回「请先扫码建立会话」错误。
func (s *Service) ensureSession(ctx context.Context, userID, headerToken string) (*wiseDomain.Session, *apperror.AppError) {
	if sess, err := s.getSession(ctx, userID); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "读取会话缓存失败", err)
	} else if sess != nil {
		if credential.SystemCredsFromContext(ctx, extSysUserCache.VpnCasSysCode) == nil {
			return nil, apperror.NewAppError(apperror.ErrCodeNotBound, "未绑定智慧校园账号")
		}
		return sess, nil
	}

	portal, err := s.sessionCache.GetPortal(ctx, userID)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "读取portal缓存失败", err)
	}
	if portal == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeBadRequest, "请先扫码建立会话")
	}
	id, appErr := s.resolveIdentity(ctx)
	if appErr != nil {
		return nil, appErr
	}
	token, appErr := s.resolveToken(ctx, id, userID, headerToken)
	if appErr != nil {
		return nil, appErr
	}
	return s.login(ctx, userID, token, portal)
}

// withSessionRetry 执行只读会话操作：缓存会话的 TTL 无法感知上游提前吊销，
// 因此失败时清缓存 → 用缓存的 portal 重登一次 → 重试一次。
// mutation（Pay/CtrlOrderPort）不可盲目重放，不适用本包装。
func (s *Service) withSessionRetry(ctx context.Context, userID, headerToken string, op func(sess *wiseDomain.Session) *apperror.AppError) *apperror.AppError {
	sess, appErr := s.ensureSession(ctx, userID, headerToken)
	if appErr != nil {
		return appErr
	}
	if opErr := op(sess); opErr != nil {
		s.invalidateSession(ctx, userID)
		if sess, appErr = s.ensureSession(ctx, userID, headerToken); appErr != nil {
			return appErr
		}
		return op(sess)
	}
	return nil
}

// invalidateSession 清除缓存会话，让下一次请求用持久化的 portal 重建。
// 用于「会话已不可用、但不允许重放」的 mutation 失败路径：不重放，只让下次重试自愈。
func (s *Service) invalidateSession(ctx context.Context, userID string) {
	if err := s.sessionCache.DelSession(ctx, userID); err != nil {
		logger.SysError("清除 88wise 会话缓存失败: " + err.Error())
	}
}

// ---------- 公开接口 ----------

// DeviceInfo 设备信息 VO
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
	// 先更新 portal 缓存，ensureSession 在 cache miss 时需要用它来登录。
	if err := s.sessionCache.SetPortal(ctx, userID, portalURL, portalTTL); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "缓存portal失败", err)
	}
	var scanResp *wiseDomain.ScanPosResponse
	if appErr := s.withSessionRetry(ctx, userID, headerToken, func(sess *wiseDomain.Session) *apperror.AppError {
		resp, err := s.client.ScanPos(ctx, portalURL, sess.Cookies)
		if err != nil {
			return apperror.WrapAppError(apperror.ErrCodeUpstreamError, "识别设备失败", err)
		}
		scanResp = resp
		return nil
	}); appErr != nil {
		return nil, appErr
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
	sess, appErr := s.ensureSession(ctx, userID, headerToken)
	if appErr != nil {
		return nil, appErr
	}

	if _, err := s.client.SelectPurse(ctx, sess.SiteID, sess.PurseNum, sess.Cookies); err != nil {
		s.invalidateSession(ctx, userID)
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "选择钱包失败", err)
	}

	quote, err := s.client.GetQuote(ctx, sess.SiteID, wiseDomain.SingleRouteWaterMode, 1, sess.Cookies)
	if err != nil {
		s.invalidateSession(ctx, userID)
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "获取计费选项失败", err)
	}

	option, appErr := findQuoteOption(quote, req.OptionIndex)
	if appErr != nil {
		return nil, appErr
	}

	startReq := &wiseDomain.StartOrderRequest{
		Pos:         wiseDomain.StartOrderPos{ID: req.PosID},
		Option:      *option,
		OptionIndex: option.Index,
		Type:        resolvePayTypeCode(req.PayType),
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
		s.invalidateSession(ctx, userID)
		return nil, apperror.WrapUpstreamOutcome("发起支付失败", err)
	}
	return &PayResult{Serial: resp.Serial}, nil
}

// findQuoteOption 在计费选项中按索引查找可用项；未找到返回 INVALID_PARAM。
func findQuoteOption(quote *wiseDomain.QuoteResponse, optionIndex int) (*wiseDomain.QuoteOption, *apperror.AppError) {
	for i := range quote.Options {
		if quote.Options[i].Index == optionIndex && quote.Options[i].Active {
			return &quote.Options[i], nil
		}
	}
	return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的计费选项")
}

// resolvePayTypeCode 把业务支付方式映射为平台支付类型码（默认一卡通）。
func resolvePayTypeCode(payType string) int {
	if payType == "alipay" {
		return wiseDomain.PayTypeAlipay
	}
	return wiseDomain.PayTypeYKT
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
	sess, appErr := s.ensureSession(ctx, userID, headerToken)
	if appErr != nil {
		return appErr
	}
	if err := s.client.CmdCtrlOrderPort(ctx, req, sess.Cookies); err != nil {
		s.invalidateSession(ctx, userID)
		return apperror.WrapUpstreamOutcome("控制端口失败", err)
	}
	return nil
}

// TodayOrders 查询当日订单
func (s *Service) TodayOrders(ctx context.Context, userID, headerToken string) ([]OrderVO, *apperror.AppError) {
	var orders []wiseDomain.OrderListResponse
	if appErr := s.withSessionRetry(ctx, userID, headerToken, func(sess *wiseDomain.Session) *apperror.AppError {
		list, err := s.client.QueryOrderList(ctx, sess.Cookies)
		if err != nil {
			return apperror.WrapAppError(apperror.ErrCodeUpstreamError, "查询订单失败", err)
		}
		orders = list
		return nil
	}); appErr != nil {
		return nil, appErr
	}

	result := make([]OrderVO, 0, len(orders))
	for _, o := range orders {
		result = append(result, OrderVO{
			Serial:     o.Serial,
			CreateDate: o.CreateDate,
			SceneName:  o.Scene.Name,
			PosName:    strconv.Itoa(o.Pos.ID) + " " + o.Pos.Name,
			Prepay:     o.Prepay,
			ActualPay:  o.ActualPay,
			StateName:  o.State.Name,
		})
	}
	return result, nil
}
