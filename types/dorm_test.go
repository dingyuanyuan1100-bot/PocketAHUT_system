package types

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDormBuildingListResponseGetCode(t *testing.T) {
	resp := DormBuildingListResponse{Code: 200}

	require.Equal(t, 200, resp.GetCode())
}

func TestFloatOneDecimalMarshalJSON(t *testing.T) {
	type payload struct {
		Accuracy FloatOneDecimal `json:"accuracy"`
	}

	data, err := json.Marshal(payload{Accuracy: FloatOneDecimal(12.34)})

	require.NoError(t, err)
	require.JSONEq(t, `{"accuracy":12.3}`, string(data))
}

func TestDormSignResponseJSONTags(t *testing.T) {
	resp := DormSignResponse{
		Code:    200,
		Success: true,
		Msg:     "ok",
		Data:    map[string]string{"task": "done"},
	}

	data, err := json.Marshal(resp)

	require.NoError(t, err)
	require.JSONEq(t, `{"code":200,"success":true,"msg":"ok","data":{"task":"done"}}`, string(data))
}
