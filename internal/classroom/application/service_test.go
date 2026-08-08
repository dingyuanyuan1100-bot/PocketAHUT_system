package application

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/pkg/apperror"
	"github.com/stretchr/testify/require"
)

// newClassroomTestServer 构造模拟空教室 API 的测试 server（基础地址为 http 硬编码域名）。
func newClassroomTestServer(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv
}

// newRoutingTransport 构造将所有出站连接重定向到 srv 的 http.Transport。
// 客户端请求仍按原 URL 发出，但实际连接落在测试 server 上。
// 支持并发调用：transport 可复用，测试结束时关闭空闲连接。
func newRoutingTransport(t *testing.T, srv *httptest.Server) *http.Transport {
	t.Helper()
	addr := srv.Listener.Addr().String()
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, addr)
		},
	}
	t.Cleanup(tr.CloseIdleConnections)
	return tr
}

// newFreeRequest 构造合法空教室查询请求。
func newFreeRequest(timeSlot string) *FreeRequest {
	return &FreeRequest{XQMC: "东校区", LHMC: "一教", QueryDate: "2026-06-20", TimeSlot: timeSlot}
}

// TestQueryFree_InvalidTimeSlot 非法 timeSlot 返回 INVALID_PARAM，不发起上游请求。
func TestQueryFree_InvalidTimeSlot(t *testing.T) {
	svc := NewService(client.NewClassroomClient(nil, ""))

	rows, appErr := svc.QueryFree(newFreeRequest("10-12"))

	require.Nil(t, rows)
	require.NotNil(t, appErr)
	require.Equal(t, apperror.ErrCodeInvalidParam, appErr.Code)
}

// TestQueryFree_SimpleSlot 简单时间段（无附加检查）原样返回所有教室行。
func TestQueryFree_SimpleSlot(t *testing.T) {
	srv := newClassroomTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/prod-api/system/info/free", r.URL.Path)
		require.Equal(t, "2026-06-20", r.URL.Query().Get("queryDate"))
		require.Equal(t, "1-2", r.URL.Query().Get("timeSlot"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total":2,"rows":[
			{"ZWS":"A101","JSMC":"一教101","timeSlots":{"01":0,"02":1}},
			{"ZWS":"A102","JSMC":"一教102","timeSlots":{"01":0,"02":0}}
		]}`))
	}))
	svc := NewService(client.NewClassroomClient(newRoutingTransport(t, srv), ""))

	rows, appErr := svc.QueryFree(newFreeRequest("1-2"))

	require.Nil(t, appErr)
	require.Len(t, rows, 2)
	require.Equal(t, "A101", rows[0].ZWS)
	require.Equal(t, "一教101", rows[0].JSMC)
}

// TestQueryFree_CompoundSlotFiltersOccupied 复合时间段（如 1-4）过滤附加检查节次被占用的教室。
func TestQueryFree_CompoundSlotFiltersOccupied(t *testing.T) {
	srv := newClassroomTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "1-2", r.URL.Query().Get("timeSlot")) // 复合 1-4 映射为 1-2 查询
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total":2,"rows":[
			{"ZWS":"A101","JSMC":"一教101","timeSlots":{"03":1,"04":0}},
			{"ZWS":"A102","JSMC":"一教102","timeSlots":{"03":0,"04":0}}
		]}`))
	}))
	svc := NewService(client.NewClassroomClient(newRoutingTransport(t, srv), ""))

	rows, appErr := svc.QueryFree(newFreeRequest("1-4"))

	require.Nil(t, appErr)
	require.Len(t, rows, 1, "第 3 节被占用的教室应被过滤")
	require.Equal(t, "A102", rows[0].ZWS)
}

// TestQueryFree_UpstreamError 上游请求失败时返回 UPSTREAM_ERROR。
func TestQueryFree_UpstreamError(t *testing.T) {
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return nil, errors.New("dial tcp: connection refused")
		},
	}
	svc := NewService(client.NewClassroomClient(tr, ""))

	_, appErr := svc.QueryFree(newFreeRequest("1-2"))

	require.NotNil(t, appErr)
	require.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}
