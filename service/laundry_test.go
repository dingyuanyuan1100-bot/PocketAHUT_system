package service

import (
	"errors"
	"testing"

	"github.com/domye/campus/types"
	"github.com/stretchr/testify/require"
)

type laundryQueryCall struct {
	positionId string
	page       int
	pageSize   int
	floorCode  string
}

type fakeLaundryGateway struct {
	responses map[string]*types.LaundryDeviceQueryResponse
	err       error
	calls     []laundryQueryCall
}

func (f *fakeLaundryGateway) QueryLaundryDevices(positionId string, page, pageSize int, floorCode string) (*types.LaundryDeviceQueryResponse, error) {
	f.calls = append(f.calls, laundryQueryCall{
		positionId: positionId,
		page:       page,
		pageSize:   pageSize,
		floorCode:  floorCode,
	})
	if f.err != nil {
		return nil, f.err
	}
	if f.responses != nil {
		return f.responses[floorCode], nil
	}
	return nil, nil
}

func laundryResponse(items ...types.LaundryDeviceItem) *types.LaundryDeviceQueryResponse {
	return &types.LaundryDeviceQueryResponse{
		Data: &types.LaundryDeviceListData{Items: items},
	}
}

func TestGetMapValReturnsMappedBuildingAndPosition(t *testing.T) {
	building, err := getMapVal("NewS", "23")
	require.NoError(t, err)
	require.Equal(t, "J1", building)

	position, err := getMapVal("OldS", "05/p")
	require.NoError(t, err)
	require.Equal(t, "8984", position)

	_, err = getMapVal("Unknown", "01")
	require.ErrorContains(t, err, "暂不支持洗衣机查询")

	_, err = getMapVal("NewS", "99")
	require.ErrorContains(t, err, "楼栋 99")
}

func TestBuildFloorCodesAppliesBuildingRules(t *testing.T) {
	tests := []struct {
		name  string
		ldId  string
		floor string
		want  []string
	}{
		{name: "all floors building", ldId: "01", floor: "3", want: []string{""}},
		{name: "default two requests", ldId: "09", floor: "4", want: []string{"04", "4"}},
		{name: "building 05 extra 06", ldId: "05", floor: "1", want: []string{"01", "1", "06"}},
		{name: "building 05 replace other", ldId: "05", floor: "6", want: []string{"其它", "6"}},
		{name: "building 06 extra 07 other", ldId: "06", floor: "7", want: []string{"07", "7", "07", "其它"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, buildFloorCodes(tt.ldId, tt.floor))
		})
	}
}

func TestMatchDeviceBuildingHandlesNumericAndNamedCodes(t *testing.T) {
	require.True(t, matchDeviceBuilding("5A一楼左侧", "5"))
	require.False(t, matchDeviceBuilding("56一楼左侧", "5"))
	require.True(t, matchDeviceBuilding("J1一楼左侧", "J1"))
	require.False(t, matchDeviceBuilding("J2一楼左侧", "J1"))
}

func TestExtractFloorFromNameSupportsMultipleNamingStyles(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{name: "5A12楼左侧", want: "12"},
		{name: "5A三楼右侧", want: "3"},
		{name: "J1-02左侧", want: "2"},
		{name: "B2东右侧", want: "2"},
		{name: "无楼层信息", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, extractFloorFromName(tt.name))
		})
	}
}

func TestLaundryFetchAndFilterFiltersBuildingFloorAndDuplicates(t *testing.T) {
	gateway := &fakeLaundryGateway{responses: map[string]*types.LaundryDeviceQueryResponse{
		"01": laundryResponse(
			types.LaundryDeviceItem{Id: 1, Name: "5A1楼左侧", State: 1},
			types.LaundryDeviceItem{Id: 2, Name: "5A2楼右侧", State: 1},
			types.LaundryDeviceItem{Id: 3, Name: "5B1楼左侧", State: 1},
		),
		"1": laundryResponse(
			types.LaundryDeviceItem{Id: 1, Name: "5A1楼左侧", State: 1},
			types.LaundryDeviceItem{Id: 4, Name: "5A1楼右侧", State: 0},
		),
	}}
	svc := NewLaundryService(gateway)

	items := svc.fetchAndFilter("8984", []string{"01", "1"}, "5A", map[int]bool{}, true, "1")

	require.Equal(t, []types.LaundryDeviceItem{
		{Id: 1, Name: "5A1楼左侧", State: 1},
		{Id: 4, Name: "5A1楼右侧", State: 0},
	}, items)
	require.Equal(t, []laundryQueryCall{
		{positionId: "8984", page: 1, pageSize: 200, floorCode: "01"},
		{positionId: "8984", page: 1, pageSize: 200, floorCode: "1"},
	}, gateway.calls)
}

func TestQueryLaundryDevicesByFloorGroupsMatchingDevices(t *testing.T) {
	gateway := &fakeLaundryGateway{responses: map[string]*types.LaundryDeviceQueryResponse{
		"": laundryResponse(
			types.LaundryDeviceItem{Id: 1, Name: "5A一楼左侧", State: 1},
			types.LaundryDeviceItem{Id: 2, Name: "5A二楼右侧", State: 0},
			types.LaundryDeviceItem{Id: 3, Name: "5B一楼左侧", State: 1},
		),
	}}
	svc := NewLaundryService(gateway)

	result, err := svc.QueryLaundryDevicesByFloor("OldS", "05")

	require.NoError(t, err)
	require.Len(t, result, 2)
	require.Len(t, result["1"], 1)
	require.Equal(t, "5A一楼左侧", result["1"][0].Name)
	require.Len(t, result["2"], 1)
	require.Equal(t, "5A二楼右侧", result["2"][0].Name)
	require.Equal(t, []laundryQueryCall{{positionId: "8984", page: 1, pageSize: 200, floorCode: ""}}, gateway.calls)
}

func TestQueryLaundryDevicesByFloorHandlesEmptyAndGatewayError(t *testing.T) {
	emptySvc := NewLaundryService(&fakeLaundryGateway{})
	empty, err := emptySvc.QueryLaundryDevicesByFloor("OldS", "05")
	require.NoError(t, err)
	require.Empty(t, empty)

	failingSvc := NewLaundryService(&fakeLaundryGateway{err: errors.New("network down")})
	result, err := failingSvc.QueryLaundryDevicesByFloor("OldS", "05")
	require.Nil(t, result)
	require.ErrorContains(t, err, "查询洗衣机失败")
}
