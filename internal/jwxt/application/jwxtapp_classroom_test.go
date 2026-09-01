package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestQueryJwxtAppIdleClassroom(t *testing.T) {
	vpn := &stubVpnSessionManager{}
	adapter := &stubVpnAppAdapter{
		body: []byte(`{"code":"1","Msg":"success","data":[{"teachingBuildingName":"教一","classroomList":[{"classroomname":"101教室","seatnumber":"50"}]}]}`),
	}
	svc := newJwxtAppService(t, vpn, adapter)

	params := map[string]string{
		"date":       "2026-09-01",
		"nodeId":     "0102",
		"buildingId": "27",
	}
	result, err := svc.QueryJwxtAppIdleClassroom(context.Background(), "u1", params)
	require.NoError(t, err)
	require.Len(t, result, 1)
	require.Equal(t, "教一", result[0].TeachingBuildingName)
	require.Len(t, result[0].ClassroomList, 1)
	require.Equal(t, "101教室", result[0].ClassroomList[0].Classroomname)
	require.Equal(t, "50", result[0].ClassroomList[0].Seatnumber)
}
