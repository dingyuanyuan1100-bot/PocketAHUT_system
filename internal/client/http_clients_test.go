package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	elecDomain "github.com/domye/campus/internal/electricity/domain"
	laundryDomain "github.com/domye/campus/internal/laundry/domain"
	"github.com/domye/campus/pkg/password"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/require"
)

func newTestRestyClient(baseURL string) *resty.Client {
	return resty.New().SetBaseURL(baseURL)
}

func TestLaundryQueryDevicesSendsJSONBodyAndParsesResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/position/deviceDetailPage", r.URL.Path)
		require.Contains(t, r.Header.Get("Content-Type"), "application/json")
		var req laundryDomain.LaundryDeviceQueryRequest
		require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
		require.Equal(t, laundryDomain.LaundryDeviceQueryRequest{
			PositionID:   "8984",
			CategoryCode: "00",
			Page:         2,
			FloorCode:    "03",
			PageSize:     50,
		}, req)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"message":"ok","data":{"page":2,"pageSize":50,"total":1,"items":[{"id":7,"name":"washer","state":1}]}}`))
	}))
	defer server.Close()
	c := LaundryClient{BaseClient: NewBaseClient(newTestRestyClient(server.URL))}

	resp, err := c.QueryLaundryDevices(context.Background(), "8984", 2, 50, "03")

	require.NoError(t, err)
	require.Equal(t, 0, resp.Code)
	require.Equal(t, 1, resp.Data.Total)
	require.Equal(t, "washer", resp.Data.Items[0].Name)
}

func TestLaundryQueryDevicesReturnsErrorOnBusinessFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":1001,"message":"token expired","data":null}`))
	}))
	defer server.Close()
	c := LaundryClient{BaseClient: NewBaseClient(newTestRestyClient(server.URL))}

	resp, err := c.QueryLaundryDevices(context.Background(), "8984", 1, 200, "03")

	require.Nil(t, resp)
	require.ErrorContains(t, err, "1001")
	require.ErrorContains(t, err, "token expired")
}

func TestQiekjQueryMachinesSendsFormAndParsesResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/appointNew/near/newMachines", r.URL.Path)
		require.Contains(t, r.Header.Get("Content-Type"), "application/x-www-form-urlencoded")
		require.NoError(t, r.ParseForm())
		require.Equal(t, "S201811061210180000000158", r.Form.Get("shopId"))
		require.Equal(t, "00", r.Form.Get("machineTypeId"))
		require.Equal(t, "0", r.Form.Get("orgId"))
		require.Equal(t, "1", r.Form.Get("goodsPage"))
		require.Equal(t, "500", r.Form.Get("pageSize"))
		require.Empty(t, r.Form.Get("token"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":"成功","data":{"items":[` +
			`{"goodsId":1010189339,"goodsName":"K2西六楼进门机","deviceWorkStatus":10,"isReserve":1,"endUseTimeValue":""},` +
			`{"goodsId":1010192433,"goodsName":"K2栋3楼新洗衣机","deviceWorkStatus":20,"isReserve":1,"endUseTimeValue":"13分钟"}]}}`))
	}))
	defer server.Close()
	c := QiekjClient{BaseClient: NewBaseClient(newTestRestyClient(server.URL))}

	resp, err := c.QueryMachines(context.Background(), "S201811061210180000000158", 1, laundryDomain.QiekjMachinePageSize)

	require.NoError(t, err)
	require.Equal(t, 0, resp.Code)
	require.Len(t, resp.Data.Items, 2)
	require.Equal(t, int64(1010189339), resp.Data.Items[0].GoodsID)
	require.Equal(t, "K2西六楼进门机", resp.Data.Items[0].GoodsName)
	require.Equal(t, 10, resp.Data.Items[0].DeviceWorkStatus)
	require.Empty(t, resp.Data.Items[0].EndUseTimeValue, "空闲机器无剩余时间文案")
	require.Equal(t, "K2栋3楼新洗衣机", resp.Data.Items[1].GoodsName)
	require.Equal(t, 20, resp.Data.Items[1].DeviceWorkStatus)
	require.Equal(t, "13分钟", resp.Data.Items[1].EndUseTimeValue)
}

func TestQiekjQueryMachinesReturnsErrorOnBusinessFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":5001,"msg":"shop 不存在","data":null}`))
	}))
	defer server.Close()
	c := QiekjClient{BaseClient: NewBaseClient(newTestRestyClient(server.URL))}

	resp, err := c.QueryMachines(context.Background(), "bad", 1, laundryDomain.QiekjMachinePageSize)

	require.Nil(t, resp)
	require.ErrorContains(t, err, "5001")
	require.ErrorContains(t, err, "shop 不存在")
}

func TestDormLoginSendsFormDataAndRequiresRefreshToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/api/flySource-auth/oauth/token", r.URL.Path)
		require.Equal(t, "Basic test-provider-client", r.Header.Get("Authorization"))
		require.NoError(t, r.ParseForm())
		require.Equal(t, "student", r.Form.Get("username"))
		require.Equal(t, password.MD5Hash("secret"), r.Form.Get("password"))
		require.Equal(t, "account", r.Form.Get("type"))
		require.Equal(t, "password", r.Form.Get("grant_type"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"refresh_token":"refresh-token","username":"student","nick_name":"tester","expires_in":3600}`))
	}))
	defer server.Close()
	c := DormClient{BaseClient: NewBaseClient(newTestRestyClient(server.URL)), basicAuth: "Basic test-provider-client"}

	resp, err := c.DormLogin(context.Background(), "student", "secret")

	require.NoError(t, err)
	require.Equal(t, "refresh-token", resp.RefreshToken)
	require.Equal(t, "student", resp.Username)
	require.Equal(t, "tester", resp.NickName)
}

func TestDormLoginUsesErrorMessageFromErrorResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"msg":"bad credentials"}`))
	}))
	defer server.Close()
	c := DormClient{BaseClient: NewBaseClient(newTestRestyClient(server.URL)), basicAuth: "Basic test-provider-client"}

	resp, err := c.DormLogin(context.Background(), "student", "wrong")

	require.Nil(t, resp)
	require.EqualError(t, err, "bad credentials")
}

// TestDormSignedRequestRejectsUnparsablePath 路径无法解析时必须返回错误而不是 panic。
// 回归：url.Parse 的错误被丢弃，出错时 parsedURL 为 nil，直接取 .Path 即 nil 解引用。
func TestDormSignedRequestRejectsUnparsablePath(t *testing.T) {
	c := DormClient{BaseClient: NewBaseClient(newTestRestyClient("http://127.0.0.1:1")), basicAuth: "Basic test-provider-client"}

	require.NotPanics(t, func() {
		status, err := c.DoSignedRequest(context.Background(), "token", http.MethodGet, "http://[::1]:namedport/api", nil, nil, nil)
		require.Error(t, err)
		require.Zero(t, status)
	})
}

func TestElectricityDoRequestSendsCookiesAndFormBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/query", r.URL.Path)
		cookie, err := r.Cookie("SESSION")
		require.NoError(t, err)
		require.Equal(t, "cookie-value", cookie.Value)
		require.NoError(t, r.ParseForm())
		require.Equal(t, "301", r.Form.Get("Room_No"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok","Data":{"RemainAmp":12.5}}`))
	}))
	defer server.Close()
	c := &ElectricityClient{BaseClient: NewBaseClient(newTestRestyClient(server.URL))}
	var result elecDomain.ElectricityBalanceResponse

	err := c.doRequest(context.Background(), "POST", "/query", map[string]string{"Room_No": "301"}, &result, map[string]string{"SESSION": "cookie-value"})

	require.NoError(t, err)
	require.Equal(t, 0, result.Code)
	require.Equal(t, 12.5, result.Data.RemainAmp)
}
