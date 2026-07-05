package types

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestElectricityBalanceResponseGetCode(t *testing.T) {
	resp := ElectricityBalanceResponse{Code: 200}

	require.Equal(t, 200, resp.GetCode())
}

func TestElectricityBalanceRequestJSONTags(t *testing.T) {
	req := ElectricityBalanceRequest{
		Xiaoqu: "xq01",
		LdName: "Building A",
		LdId:   "ld001",
		RoomNo: "101",
	}

	data, err := json.Marshal(req)

	require.NoError(t, err)
	require.JSONEq(t, `{"xiaoqu":"xq01","ld_Name":"Building A","ld_Id":"ld001","Room_No":"101"}`, string(data))
}

func TestElectricityLoginResultOmitsEmptyCookies(t *testing.T) {
	data, err := json.Marshal(ElectricityLoginResult{
		Success: true,
		Code:    200,
		Msg:     "ok",
	})

	require.NoError(t, err)
	require.JSONEq(t, `{"success":true,"code":200,"msg":"ok"}`, string(data))
}

func TestElectricityLoginResultIncludesCookies(t *testing.T) {
	data, err := json.Marshal(ElectricityLoginResult{
		Success: true,
		Code:    200,
		Msg:     "ok",
		Cookies: map[string]string{"SESSION": "abc"},
	})

	require.NoError(t, err)
	require.JSONEq(t, `{"success":true,"code":200,"msg":"ok","cookies":{"SESSION":"abc"}}`, string(data))
}
