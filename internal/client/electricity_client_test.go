package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	elecDomain "github.com/domye/campus/internal/electricity/domain"
	"github.com/domye/campus/pkg/operationoutcome"
	"github.com/domye/campus/pkg/session"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newMemManager 内存凭证管理器替身（map 模拟 token 存储），供电费客户端测试注入。
func newMemManager() *session.CredentialManager {
	var (
		mu    sync.Mutex
		creds = map[string]string{}
	)
	return session.NewCredentialManager(
		"test",
		func(ctx context.Context, key string) (string, bool, error) {
			mu.Lock()
			defer mu.Unlock()
			token, ok := creds[key]
			return token, ok, nil
		},
		func(ctx context.Context, key, token string) error {
			mu.Lock()
			defer mu.Unlock()
			creds[key] = token
			return nil
		},
	)
}

// newElectricityClient 构造指向测试 server 的 ElectricityClient（凭据管理器可注入）。
func newElectricityClient(t *testing.T, srv *httptest.Server, credMgr *session.CredentialManager) *ElectricityClient {
	t.Helper()
	return &ElectricityClient{
		BaseClient: NewBaseClient(resty.New().SetBaseURL(srv.URL).SetTimeout(5 * time.Second)),
		credMgr:    credMgr,
		username:   "20260001",
		password:   "secret",
	}
}

// presaveElectricityCreds 预置有效凭证，跳过首登。
func presaveElectricityCreds(t *testing.T, credMgr *session.CredentialManager) {
	t.Helper()
	require.NoError(t, credMgr.Save(context.Background(), "default", &session.CachedCredential{Cookies: map[string]string{"SID": "sess-1"}}))
}

// TestElectricityRequestAutoLoginAndReloginOnUnauthorized 首次自动登录，检测到未授权后强制重登并重试。
func TestElectricityRequestAutoLoginAndReloginOnUnauthorized(t *testing.T) {
	var loginHits atomic.Int64
	var roomHits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/Account/LoginService":
			loginHits.Add(1)
			http.SetCookie(w, &http.Cookie{Name: "SID", Value: "session-1", Path: "/"})
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok"}`))
		case "/Charge/GetIMS_AHUTService":
			roomHits.Add(1)
			if roomHits.Load() == 1 {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"Code":10001,"Msg":"未登录"}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok","Data":{"room_id":"301"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	c := newElectricityClient(t, srv, newMemManager())

	var result elecDomain.ElectricityRoomInfoResponse
	err := c.ElectricityRequest(context.Background(), "POST", "/Charge/GetIMS_AHUTService", map[string]string{"xiaoqu": "东区"}, &result)

	require.NoError(t, err)
	assert.Equal(t, 0, result.Code)
	assert.Equal(t, int64(2), loginHits.Load(), "首登 + 未授权重登应各一次")
	assert.Equal(t, int64(2), roomHits.Load())
}

// TestElectricityGetRoomChargeInfo 命中缓存凭证直接查询房间信息。
func TestElectricityGetRoomChargeInfo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/Charge/GetIMS_AHUTService", r.URL.Path)
		cookie, err := r.Cookie("SID")
		require.NoError(t, err)
		require.Equal(t, "sess-1", cookie.Value)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok","Data":{"room_id":"301","RemainAmp":12.5}}`))
	}))
	t.Cleanup(srv.Close)
	mgr := newMemManager()
	presaveElectricityCreds(t, mgr)
	c := newElectricityClient(t, srv, mgr)

	info, err := c.GetRoomChargeInfo(context.Background(), "东区", "1", "301", "room")

	require.NoError(t, err)
	require.NotNil(t, info)
	assert.Equal(t, "301", info.RoomID)
	assert.Equal(t, 12.5, info.RemainAmp)
}

// TestElectricityGetRoomChargeInfoNoData 房间接口未返回数据时报错。
func TestElectricityGetRoomChargeInfoNoData(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok","Data":null}`))
	}))
	t.Cleanup(srv.Close)
	mgr := newMemManager()
	presaveElectricityCreds(t, mgr)
	c := newElectricityClient(t, srv, mgr)

	_, err := c.GetRoomChargeInfo(context.Background(), "东区", "1", "301", "room")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "未返回数据")
}

// TestElectricityCreateIMSOrder 创建订单返回平台订单号。
func TestElectricityCreateIMSOrder(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/Charge/CreateIMSOrder", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok","Data":{"OrderNo":"ORD-1"}}`))
	}))
	t.Cleanup(srv.Close)
	mgr := newMemManager()
	presaveElectricityCreds(t, mgr)
	c := newElectricityClient(t, srv, mgr)

	orderNo, err := c.CreateIMSOrder(context.Background(), 50.5, "东区", "301")

	require.NoError(t, err)
	assert.Equal(t, "ORD-1", orderNo)
}

// TestElectricityCreateIMSOrderEmptyOrderNo 未返回订单号时报错。
func TestElectricityCreateIMSOrderEmptyOrderNo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok","Data":{"OrderNo":""}}`))
	}))
	t.Cleanup(srv.Close)
	mgr := newMemManager()
	presaveElectricityCreds(t, mgr)
	c := newElectricityClient(t, srv, mgr)

	_, err := c.CreateIMSOrder(context.Background(), 10, "东区", "301")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "缺少订单号")
	assert.True(t, operationoutcome.IsEffectUnknown(err), "上游声称成功但丢失订单号时无法证明是否已建单")
}

func TestElectricityCreateIMSOrderDispatchFailureIsEffectUnknown(t *testing.T) {
	var orderHits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Charge/CreateIMSOrder" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		orderHits.Add(1)
		hijacker, ok := w.(http.Hijacker)
		require.True(t, ok)
		conn, _, err := hijacker.Hijack()
		require.NoError(t, err)
		_ = conn.Close()
	}))
	t.Cleanup(srv.Close)
	mgr := newMemManager()
	presaveElectricityCreds(t, mgr)
	c := newElectricityClient(t, srv, mgr)

	_, err := c.CreateIMSOrder(context.Background(), 10, "东区", "301")

	require.Error(t, err)
	assert.True(t, operationoutcome.IsEffectUnknown(err))
	assert.Equal(t, int64(1), orderHits.Load(), "mutation must not be replayed")
}

func TestElectricityCreateIMSOrderLoginFailureIsNotEffectUnknown(t *testing.T) {
	var orderHits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/Account/LoginService":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"Code":1,"Msg":"login rejected"}`))
		case "/Charge/CreateIMSOrder":
			orderHits.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	t.Cleanup(srv.Close)
	c := newElectricityClient(t, srv, newMemManager())

	_, err := c.CreateIMSOrder(context.Background(), 10, "东区", "301")

	require.Error(t, err)
	assert.False(t, operationoutcome.IsEffectUnknown(err), "login rejection occurs before order dispatch")
	assert.Zero(t, orderHits.Load())
}

// TestElectricityGetChargeOrderStatus 查询订单状态返回 TradeState。
func TestElectricityGetChargeOrderStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/Pay/GetOrderStatusService", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok","Data":{"TradeState":"S"}}`))
	}))
	t.Cleanup(srv.Close)
	mgr := newMemManager()
	presaveElectricityCreds(t, mgr)
	c := newElectricityClient(t, srv, mgr)

	state, err := c.GetChargeOrderStatus(context.Background(), "ORD-1")

	require.NoError(t, err)
	assert.Equal(t, "S", state)
}

// TestElectricityGetChargeOrderDetail 查询订单支付明细。
func TestElectricityGetChargeOrderDetail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/Pay/PayHistoryDetailService", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok","Data":{"PayWayName":"微信","TranNo":"T-1","TranAmt":50.5}}`))
	}))
	t.Cleanup(srv.Close)
	mgr := newMemManager()
	presaveElectricityCreds(t, mgr)
	c := newElectricityClient(t, srv, mgr)

	detail, err := c.GetChargeOrderDetail(context.Background(), "ORD-1")

	require.NoError(t, err)
	require.NotNil(t, detail)
	assert.Equal(t, "微信", detail.PayWayName)
	assert.Equal(t, 50.5, detail.TranAmt)
}

// TestElectricityGetWeChatPayURL 从 302 中提取微信 Native 支付链接。
func TestElectricityGetWeChatPayURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/Pay/OrderPayment/", r.URL.Path)
		assert.Equal(t, "ORD-1", r.URL.Query().Get("orderNo"))
		w.Header().Set("Location", "http://example.com/WeiXinPayQR?url=weixin%3A%2F%2Fwxpay%2Fbizpayurl%3Fpr%3Dabc")
		w.WriteHeader(http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	mgr := newMemManager()
	presaveElectricityCreds(t, mgr)
	c := newElectricityClient(t, srv, mgr)

	payURL, err := c.GetWeChatPayURL(context.Background(), "ORD-1")

	require.NoError(t, err)
	assert.Equal(t, "weixin://wxpay/bizpayurl?pr=abc", payURL)
}

// TestElectricityGetWeChatPayURLReloginRetry 首次未拿到支付链接时重登后重试成功。
func TestElectricityGetWeChatPayURLReloginRetry(t *testing.T) {
	var loginHits atomic.Int64
	var payHits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/Account/LoginService":
			loginHits.Add(1)
			http.SetCookie(w, &http.Cookie{Name: "SID", Value: "fresh", Path: "/"})
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok"}`))
		case "/Pay/OrderPayment/":
			if payHits.Add(1) == 1 {
				w.WriteHeader(http.StatusOK)
				return
			}
			w.Header().Set("Location", "http://example.com/WeiXinPayQR?url=weixin%3A%2F%2Fwxpay%2Fbizpayurl%3Fpr%3Dxyz")
			w.WriteHeader(http.StatusFound)
		}
	}))
	t.Cleanup(srv.Close)
	mgr := newMemManager()
	presaveElectricityCreds(t, mgr)
	c := newElectricityClient(t, srv, mgr)

	payURL, err := c.GetWeChatPayURL(context.Background(), "ORD-1")

	require.NoError(t, err)
	assert.Equal(t, "weixin://wxpay/bizpayurl?pr=xyz", payURL)
	assert.Equal(t, int64(1), loginHits.Load(), "仅重登一次")
	assert.Equal(t, int64(2), payHits.Load())
}

// TestElectricityGetWeChatPayURLNoPayURL 重登后仍未拿到支付链接时报错。
func TestElectricityGetWeChatPayURLNoPayURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/Account/LoginService":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok"}`))
		case "/Pay/OrderPayment/":
			w.WriteHeader(http.StatusOK)
		}
	}))
	t.Cleanup(srv.Close)
	mgr := newMemManager()
	presaveElectricityCreds(t, mgr)
	c := newElectricityClient(t, srv, mgr)

	_, err := c.GetWeChatPayURL(context.Background(), "ORD-1")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "订单不存在或已超时")
}

// TestElectricityRequestLoginFailure 首登失败时上抛错误（不做默认兜底）。
func TestElectricityRequestLoginFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Code":10001,"Msg":"登录失败"}`))
	}))
	t.Cleanup(srv.Close)
	c := newElectricityClient(t, srv, newMemManager())

	var result elecDomain.ElectricityRoomInfoResponse
	err := c.ElectricityRequest(context.Background(), "POST", "/x", nil, &result)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "登录失败")
}
