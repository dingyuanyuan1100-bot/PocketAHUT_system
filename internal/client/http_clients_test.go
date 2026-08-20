package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/password"
	classroomDomain "github.com/domye/campus/internal/classroom/domain"
	elecDomain "github.com/domye/campus/internal/electricity/domain"
	laundryDomain "github.com/domye/campus/internal/laundry/domain"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/require"
)

func newTestRestyClient(baseURL string) *resty.Client {
	return resty.New().SetBaseURL(baseURL)
}

func TestClassroomQueryFreeSendsExpectedQueryAndParsesResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, "/prod-api/system/info/free", r.URL.Path)
		require.Equal(t, "East", r.URL.Query().Get("XQMC"))
		require.Equal(t, "BuildingA", r.URL.Query().Get("LHMC"))
		require.Equal(t, "2026-07-06", r.URL.Query().Get("queryDate"))
		require.Equal(t, "1-2", r.URL.Query().Get("timeSlot"))
		require.Equal(t, "30", r.URL.Query().Get("ZWS"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total":1,"rows":[{"JSMC":"101","ZWS":"30"}]}`))
	}))
	defer server.Close()
	c := ClassroomClient{BaseClient: NewBaseClient(newTestRestyClient(server.URL))}

	resp, err := c.QueryFree(&classroomDomain.ClassroomFreeRequest{
		XQMC: "East", LHMC: "BuildingA", QueryDate: "2026-07-06", TimeSlot: "1-2", ZWS: 30,
	})

	require.NoError(t, err)
	require.Equal(t, 1, resp.Total)
	require.Equal(t, "101", resp.Rows[0].JSMC)
	require.Equal(t, "30", resp.Rows[0].ZWS)
}

func TestClassroomQueryFreeReturnsErrorForNonOKStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()
	c := ClassroomClient{BaseClient: NewBaseClient(newTestRestyClient(server.URL))}

	resp, err := c.QueryFree(&classroomDomain.ClassroomFreeRequest{})

	require.Nil(t, resp)
	require.ErrorContains(t, err, "502")
}

func TestLaundryQueryDevicesSendsJSONBodyAndParsesResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/position/deviceDetailPage", r.URL.Path)
		require.Contains(t, r.Header.Get("Content-Type"), "application/json")
		var req laundryDomain.LaundryDeviceQueryRequest
		require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
		require.Equal(t, laundryDomain.LaundryDeviceQueryRequest{
			PositionId:   "8984",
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

	resp, err := c.QueryLaundryDevices("8984", 2, 50, "03")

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

	resp, err := c.QueryLaundryDevices("8984", 1, 200, "03")

	require.Nil(t, resp)
	require.ErrorContains(t, err, "1001")
	require.ErrorContains(t, err, "token expired")
}

func TestQiekjQueryMachinesSendsFormAndParsesResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "//machineModel/near/machines", r.URL.Path)
		require.Contains(t, r.Header.Get("Content-Type"), "application/x-www-form-urlencoded")
		require.NoError(t, r.ParseForm())
		require.Equal(t, "202605040008490000013837919062", r.Form.Get("shopId"))
		require.Equal(t, "c9892cb4-bd78-40f6-83c2-ba73383b090a", r.Form.Get("machineTypeId"))
		require.Equal(t, "200", r.Form.Get("pageSize"))
		require.Equal(t, "1", r.Form.Get("page"))
		require.Empty(t, r.Form.Get("token"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":"成功","data":{"items":[{"id":"1101241196","type":2,"name":"G1东边3楼","status":1}],"goodsPage":2}}`))
	}))
	defer server.Close()
	c := QiekjClient{BaseClient: NewBaseClient(newTestRestyClient(server.URL))}

	resp, err := c.QueryMachines("202605040008490000013837919062", 1, 200)

	require.NoError(t, err)
	require.Equal(t, 0, resp.Code)
	require.Len(t, resp.Data.Items, 1)
	require.Equal(t, "G1东边3楼", resp.Data.Items[0].Name)
	require.Equal(t, 1, resp.Data.Items[0].Status)
	require.Equal(t, 2, resp.Data.GoodsPage)
}

func TestQiekjQueryMachinesReturnsErrorOnBusinessFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":5001,"msg":"shop 不存在","data":null}`))
	}))
	defer server.Close()
	c := QiekjClient{BaseClient: NewBaseClient(newTestRestyClient(server.URL))}

	resp, err := c.QueryMachines("bad", 1, 200)

	require.Nil(t, resp)
	require.ErrorContains(t, err, "5001")
	require.ErrorContains(t, err, "shop 不存在")
}

func TestDormLoginSendsFormDataAndRequiresRefreshToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/api/flySource-auth/oauth/token", r.URL.Path)
		require.Equal(t, constants.DormBasicAuth, r.Header.Get("Authorization"))
		require.NoError(t, r.ParseForm())
		require.Equal(t, "student", r.Form.Get("username"))
		require.Equal(t, password.MD5Hash("secret"), r.Form.Get("password"))
		require.Equal(t, "account", r.Form.Get("type"))
		require.Equal(t, "password", r.Form.Get("grant_type"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"refresh_token":"refresh-token","username":"student","nick_name":"tester","expires_in":3600}`))
	}))
	defer server.Close()
	c := DormClient{BaseClient: NewBaseClient(newTestRestyClient(server.URL))}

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
	c := DormClient{BaseClient: NewBaseClient(newTestRestyClient(server.URL))}

	resp, err := c.DormLogin(context.Background(), "student", "wrong")

	require.Nil(t, resp)
	require.EqualError(t, err, "bad credentials")
}

func TestDormDoSignedRequestAddsAuthSignQueryAndDecodesResult(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, "/api/task", r.URL.Path)
		require.Equal(t, "bearer token-1", r.Header.Get("FlySource-Auth"))
		require.NotEmpty(t, r.Header.Get("FlySource-sign"))
		require.Equal(t, "1", r.URL.Query().Get("page"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()
	c := DormClient{BaseClient: NewBaseClient(newTestRestyClient(server.URL))}
	var result map[string]bool

	status, err := c.DoSignedRequest(context.Background(), "token-1", "GET", "/api/task", map[string]string{"page": "1"}, nil, &result)

	require.NoError(t, err)
	require.Equal(t, http.StatusOK, status)
	require.True(t, result["ok"])
}

func TestElectricityLoginPostsEncryptedPasswordAndCollectsCookies(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/Account/LoginService", r.URL.Path)
		require.NoError(t, r.ParseForm())
		require.Equal(t, "electric-user", r.Form.Get("username"))
		require.NotEmpty(t, r.Form.Get("pwd"))
		require.NotEqual(t, "plain-password", r.Form.Get("pwd"))
		http.SetCookie(w, &http.Cookie{Name: "ASP.NET_SessionId", Value: "session"})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Code":0,"Msg":"ok","Data":null}`))
	}))
	defer server.Close()
	c := &ElectricityClient{BaseClient: NewBaseClient(newTestRestyClient(server.URL))}

	resp, err := c.ElectricityLogin("electric-user", "plain-password")

	require.NoError(t, err)
	require.True(t, resp.Success)
	require.Equal(t, "ok", resp.Msg)
	require.Equal(t, map[string]string{"ASP.NET_SessionId": "session"}, resp.Cookies)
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
