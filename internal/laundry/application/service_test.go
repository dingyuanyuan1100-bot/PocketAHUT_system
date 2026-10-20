package application

import (
	"github.com/domye/campus/pkg/dbutil"
	"context"
	"errors"
	"testing"

	"github.com/domye/campus/internal/laundry/domain"
	"github.com/domye/campus/pkg/apperror"
	dormDB "github.com/domye/campus/storage/database/dorm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------- 测试替身 ----------

// stubLaundryGateway 可编程的洗衣机网关替身。
type stubLaundryGateway struct {
	queryFunc func(ctx context.Context, positionID string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error)
}

func (g *stubLaundryGateway) QueryLaundryDevices(ctx context.Context, positionID string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
	return g.queryFunc(ctx, positionID, page, pageSize, floorCode)
}

var _ Gateway = (*stubLaundryGateway)(nil)

// stubQiekjGateway 可编程的 qiekj 网关替身。
type stubQiekjGateway struct {
	queryFunc func(ctx context.Context, shopID string, goodsPage, pageSize int) (*domain.QiekjMachineQueryResponse, error)
}

func (g *stubQiekjGateway) QueryMachines(ctx context.Context, shopID string, goodsPage, pageSize int) (*domain.QiekjMachineQueryResponse, error) {
	return g.queryFunc(ctx, shopID, goodsPage, pageSize)
}

var _ QiekjGateway = (*stubQiekjGateway)(nil)

// qiekjResp 构造一条 qiekj 响应。
func qiekjResp(items []domain.QiekjMachineItem) *domain.QiekjMachineQueryResponse {
	return &domain.QiekjMachineQueryResponse{Data: &domain.QiekjMachineListData{Items: items}}
}

// stubDormRepo 可配置的宿舍绑定仓储替身。
type stubDormRepo struct {
	binding *dormDB.DormBinding
	err     error
}

func (s *stubDormRepo) GetDormBindingByUserID(ctx context.Context, userID int) (*dormDB.DormBinding, error) {
	return s.binding, s.err
}
func (s *stubDormRepo) UpsertDormBinding(ctx context.Context, b *dormDB.DormBinding) error {
	return nil
}
func (s *stubDormRepo) DeleteDormBinding(ctx context.Context, userID int) error { return nil }

var _ dormDB.DormRepoInterface = (*stubDormRepo)(nil)

// deviceResp 构造一条设备查询响应。
func deviceResp(items []domain.LaundryDeviceItem) *domain.LaundryDeviceQueryResponse {
	return &domain.LaundryDeviceQueryResponse{Data: &domain.LaundryDeviceListData{Items: items}}
}

// ---------- QueryByUser ----------

// TestQueryByUserSuccess 正常查询：按楼层码去重聚合设备。
func TestQueryByUserSuccess(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionID string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		switch floorCode {
		case "03":
			return deviceResp([]domain.LaundryDeviceItem{{ID: 1, Name: "A3-01", State: 1}, {ID: 2, Name: "A3-02", State: 1}}), nil
		default: // "3"
			return deviceResp([]domain.LaundryDeviceItem{{ID: 2, Name: "A3-02", State: 1}, {ID: 3, Name: "A3-03", State: 1}}), nil
		}
	}}
	svc := NewService(gateway, nil, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}})

	result, appErr := svc.QueryByUser(context.Background(), 1, "")
	require.Nil(t, appErr)
	require.NotNil(t, result)
	require.Len(t, result.Items, 3)
	assert.Equal(t, []DeviceVO{{Name: "A3-01", State: 1}, {Name: "A3-02", State: 1}, {Name: "A3-03", State: 1}}, result.Items)
}

// TestQueryByUserFloorFilter 特殊楼栋按楼层过滤并去重。
func TestQueryByUserFloorFilter(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionID string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		switch floorCode {
		case "其它":
			return deviceResp([]domain.LaundryDeviceItem{
				{ID: 10, Name: "5A6楼01"}, {ID: 11, Name: "5A6楼02"}, {ID: 12, Name: "5B6楼01"},
			}), nil
		default: // "6"
			return deviceResp([]domain.LaundryDeviceItem{{ID: 10, Name: "5A6楼01"}, {ID: 13, Name: "5A7楼01"}}), nil
		}
	}}
	svc := NewService(gateway, nil, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "OldS", LdID: "05", RoomNo: "601"}})

	result, appErr := svc.QueryByUser(context.Background(), 1, "")
	require.Nil(t, appErr)
	require.NotNil(t, result)
	// 5B 楼栋不匹配被过滤；5A7楼01 楼层不符被过滤；5A6楼01 跨楼层码去重
	require.Len(t, result.Items, 2)
	assert.Equal(t, "5A6楼01", result.Items[0].Name)
	assert.Equal(t, "5A6楼02", result.Items[1].Name)
}

// TestQueryByUserJ1J3Extra 一层 J1-J3 楼栋额外查询 j1j3 位置并跨位置去重。
func TestQueryByUserJ1J3Extra(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionID string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		switch positionID {
		case "9284":
			if floorCode == "01" {
				return deviceResp([]domain.LaundryDeviceItem{{ID: 20, Name: "J1-101"}}), nil
			}
			return deviceResp([]domain.LaundryDeviceItem{{ID: 21, Name: "J1-201"}}), nil
		default: // "5269" j1j3
			if floorCode == "01" {
				return deviceResp([]domain.LaundryDeviceItem{{ID: 22, Name: "J1-102"}}), nil
			}
			return deviceResp([]domain.LaundryDeviceItem{{ID: 20, Name: "J1-101"}, {ID: 23, Name: "J1-202"}}), nil
		}
	}}
	svc := NewService(gateway, nil, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "23", RoomNo: "101"}})

	result, appErr := svc.QueryByUser(context.Background(), 1, "")
	require.Nil(t, appErr)
	require.NotNil(t, result)
	require.Len(t, result.Items, 4)
	names := []string{result.Items[0].Name, result.Items[1].Name, result.Items[2].Name, result.Items[3].Name}
	assert.ElementsMatch(t, []string{"J1-101", "J1-102", "J1-201", "J1-202"}, names)
}

// TestQueryByUserGatewayError 所有子查询都失败时返回上游错误，不得渲染成「没有设备」。
func TestQueryByUserGatewayError(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionID string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		return nil, errors.New("upstream down")
	}}
	svc := NewService(gateway, nil, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}})

	result, appErr := svc.QueryByUser(context.Background(), 1, "")
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// TestQueryByUserPartialFloorError 部分楼层失败时返回已得数据并标记不完整。
func TestQueryByUserPartialFloorError(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionID string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		if floorCode == "03" {
			return deviceResp([]domain.LaundryDeviceItem{{ID: 1, Name: "A3-01", State: 1}}), nil
		}
		return nil, errors.New("floor timeout")
	}}
	svc := NewService(gateway, nil, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}})

	result, appErr := svc.QueryByUser(context.Background(), 1, "")
	require.NotNil(t, result, "部分成功时必须带回已得数据")
	require.Len(t, result.Items, 1)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamPartialResult, appErr.Code)
}

// TestQueryByUserNotBound 未绑定宿舍时返回未绑定错误。
func TestQueryByUserNotBound(t *testing.T) {
	svc := NewService(&stubLaundryGateway{}, nil, &stubDormRepo{err: dbutil.ErrNotFound})

	result, appErr := svc.QueryByUser(context.Background(), 1, "")
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeNotBound, appErr.Code)
}

// TestQueryByUserDBError 查询绑定本身失败时返回 DBError，不得误报「请先绑定宿舍」。
func TestQueryByUserDBError(t *testing.T) {
	svc := NewService(&stubLaundryGateway{}, nil, &stubDormRepo{err: errors.New("db down")})

	result, appErr := svc.QueryByUser(context.Background(), 1, "")
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeDBError, appErr.Code)
}

// TestQueryByUserInvalidRoom 房间号非 3 位时拒绝。
func TestQueryByUserInvalidRoom(t *testing.T) {
	svc := NewService(&stubLaundryGateway{}, nil, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "30"}})

	result, appErr := svc.QueryByUser(context.Background(), 1, "")
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeInvalidParam, appErr.Code)
}

// TestQueryByUserUnsupportedBuilding 校区/楼栋不支持洗衣机查询时返回上游错误。
func TestQueryByUserUnsupportedBuilding(t *testing.T) {
	svc := NewService(&stubLaundryGateway{}, nil, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "05", RoomNo: "301"}})

	result, appErr := svc.QueryByUser(context.Background(), 1, "")
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// ---------- qiekj 集成 ----------

// TestQueryByUserQiekjOnly 海尔无此楼栋（山上7号楼）时仅返回 qiekj 数据。
func TestQueryByUserQiekjOnly(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionID string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		return nil, errors.New("unused")
	}}
	qiekj := &stubQiekjGateway{queryFunc: func(ctx context.Context, shopID string, goodsPage, pageSize int) (*domain.QiekjMachineQueryResponse, error) {
		return qiekjResp([]domain.QiekjMachineItem{
			{GoodsID: 1010196983, GoodsName: "山上7号楼1号机", DeviceWorkStatus: 10},   // 无楼层标识，返回全部
			{GoodsID: 1101257520, GoodsName: "山上7号楼2号机", DeviceWorkStatus: 10},   // 同上
			{GoodsID: 9000000001, GoodsName: "山上6号楼1号机", DeviceWorkStatus: 10},   // 非本栋被过滤
			{GoodsID: 9000000002, GoodsName: "山上7号楼5楼3号机", DeviceWorkStatus: 10}, // 明确5楼，与1楼不符被过滤
		}), nil
	}}
	svc := NewService(gateway, qiekj, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "07", RoomNo: "101"}})

	result, appErr := svc.QueryByUser(context.Background(), 1, "")
	require.Nil(t, appErr)
	require.NotNil(t, result)
	require.Len(t, result.Items, 2)
	assert.Equal(t, []DeviceVO{{Name: "山上7号楼1号机", State: 1}, {Name: "山上7号楼2号机", State: 1}}, result.Items)
}

// TestQueryByUserQiekjMerge 海尔与 qiekj 双数据源合并，按设备名去重。
func TestQueryByUserQiekjMerge(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionID string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		return deviceResp([]domain.LaundryDeviceItem{
			{ID: 1, Name: "G1栋3楼1号机", State: 2, FinishTime: "2026-08-09 10:00:00"},
			{ID: 2, Name: "G1栋3楼2号机", State: 1},
		}), nil
	}}
	qiekj := &stubQiekjGateway{queryFunc: func(ctx context.Context, shopID string, goodsPage, pageSize int) (*domain.QiekjMachineQueryResponse, error) {
		return qiekjResp([]domain.QiekjMachineItem{
			{GoodsID: 1101240578, GoodsName: "G1东边3楼", DeviceWorkStatus: 10},
			{GoodsID: 1101240579, GoodsName: "G1栋3楼2号机", DeviceWorkStatus: 10}, // 与海尔同名，去重
			{GoodsID: 1101240580, GoodsName: "G1栋3楼3号机", DeviceWorkStatus: 20}, // 使用中
		}), nil
	}}
	svc := NewService(gateway, qiekj, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "20", RoomNo: "301"}})

	result, appErr := svc.QueryByUser(context.Background(), 1, "")
	require.Nil(t, appErr)
	require.NotNil(t, result)
	require.Len(t, result.Items, 4)
	names := []string{result.Items[0].Name, result.Items[1].Name, result.Items[2].Name, result.Items[3].Name}
	assert.ElementsMatch(t, []string{"G1栋3楼1号机", "G1栋3楼2号机", "G1东边3楼", "G1栋3楼3号机"}, names)
	for _, it := range result.Items {
		if it.Name == "G1栋3楼3号机" {
			assert.Equal(t, domain.StateBusy, it.State) // deviceWorkStatus=20 转换为使用中
		}
	}
}

// TestQueryByUserQiekjUpstreamError qiekj 失败但海尔成功时返回海尔结果并标记不完整。
func TestQueryByUserQiekjUpstreamError(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionID string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		return deviceResp([]domain.LaundryDeviceItem{{ID: 1, Name: "G1栋3楼1号机", State: 1}}), nil
	}}
	qiekj := &stubQiekjGateway{queryFunc: func(ctx context.Context, shopID string, goodsPage, pageSize int) (*domain.QiekjMachineQueryResponse, error) {
		return nil, errors.New("qiekj down")
	}}
	svc := NewService(gateway, qiekj, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "20", RoomNo: "301"}})

	result, appErr := svc.QueryByUser(context.Background(), 1, "")
	require.Len(t, result.Items, 1)
	assert.Equal(t, "G1栋3楼1号机", result.Items[0].Name)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamPartialResult, appErr.Code)
}

// ---------- 楼层切换 ----------

// TestQueryByUserFloorOverride 指定楼层时按该楼层查询，不再使用绑定宿舍楼层。
func TestQueryByUserFloorOverride(t *testing.T) {
	var queried []string
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionID string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		queried = append(queried, floorCode)
		return deviceResp([]domain.LaundryDeviceItem{{ID: 1, Name: "10栋4楼01"}}), nil
	}}
	svc := NewService(gateway, nil, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}})

	result, appErr := svc.QueryByUser(context.Background(), 1, "4")
	require.Nil(t, appErr)
	require.NotNil(t, result)
	assert.Equal(t, "4", result.Floor)
	assert.Equal(t, []string{"04", "4"}, queried) // 绑定楼层 3 不再参与查询
}

// TestQueryByUserFloorDefaultsToBinding 未指定楼层时使用绑定宿舍楼层并在结果中回显。
func TestQueryByUserFloorDefaultsToBinding(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionID string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		return deviceResp(nil), nil
	}}
	svc := NewService(gateway, nil, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}})

	result, appErr := svc.QueryByUser(context.Background(), 1, "")
	require.Nil(t, appErr)
	assert.Equal(t, "3", result.Floor)
}

// TestQueryByUserFloorInvalid 非法楼层号返回参数错误，且不发起上游查询。
func TestQueryByUserFloorInvalid(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionID string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		t.Fatal("非法楼层不应发起上游查询")
		return nil, nil
	}}
	svc := NewService(gateway, nil, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}})

	for _, floor := range []string{"0", "31", "abc", "-1"} {
		result, appErr := svc.QueryByUser(context.Background(), 1, floor)
		require.Nil(t, result, floor)
		require.NotNil(t, appErr, floor)
		assert.Equal(t, apperror.ErrCodeInvalidParam, appErr.Code, floor)
	}
}
