package application

import (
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
	queryFunc func(ctx context.Context, positionId string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error)
}

func (g *stubLaundryGateway) QueryLaundryDevices(ctx context.Context, positionId string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
	return g.queryFunc(ctx, positionId, page, pageSize, floorCode)
}

var _ Gateway = (*stubLaundryGateway)(nil)

// stubQiekjGateway 可编程的 qiekj 网关替身。
type stubQiekjGateway struct {
	queryFunc func(ctx context.Context, shopId string, page, pageSize int) (*domain.QiekjMachineQueryResponse, error)
}

func (g *stubQiekjGateway) QueryMachines(ctx context.Context, shopId string, page, pageSize int) (*domain.QiekjMachineQueryResponse, error) {
	return g.queryFunc(ctx, shopId, page, pageSize)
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
func (s *stubDormRepo) UpsertDormBinding(ctx context.Context, b *dormDB.DormBinding) error { return nil }
func (s *stubDormRepo) DeleteDormBinding(ctx context.Context, userID int) error            { return nil }

var _ dormDB.DormRepoInterface = (*stubDormRepo)(nil)

// deviceResp 构造一条设备查询响应。
func deviceResp(items []domain.LaundryDeviceItem) *domain.LaundryDeviceQueryResponse {
	return &domain.LaundryDeviceQueryResponse{Data: &domain.LaundryDeviceListData{Items: items}}
}

// ---------- QueryByUser ----------

// TestQueryByUserSuccess 正常查询：按楼层码去重聚合设备。
func TestQueryByUserSuccess(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionId string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		switch floorCode {
		case "03":
			return deviceResp([]domain.LaundryDeviceItem{{Id: 1, Name: "A3-01", State: 1}, {Id: 2, Name: "A3-02", State: 1}}), nil
		default: // "3"
			return deviceResp([]domain.LaundryDeviceItem{{Id: 2, Name: "A3-02", State: 1}, {Id: 3, Name: "A3-03", State: 1}}), nil
		}
	}}
	svc := NewService(gateway, nil, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdId: "10", RoomNo: "301"}})

	result, appErr := svc.QueryByUser(context.Background(), 1)
	require.Nil(t, appErr)
	require.NotNil(t, result)
	require.Len(t, result.Items, 3)
	assert.Equal(t, []DeviceVO{{Name: "A3-01", State: 1}, {Name: "A3-02", State: 1}, {Name: "A3-03", State: 1}}, result.Items)
}

// TestQueryByUserFloorFilter 特殊楼栋按楼层过滤并去重。
func TestQueryByUserFloorFilter(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionId string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		switch floorCode {
		case "其它":
			return deviceResp([]domain.LaundryDeviceItem{
				{Id: 10, Name: "5A6楼01"}, {Id: 11, Name: "5A6楼02"}, {Id: 12, Name: "5B6楼01"},
			}), nil
		default: // "6"
			return deviceResp([]domain.LaundryDeviceItem{{Id: 10, Name: "5A6楼01"}, {Id: 13, Name: "5A7楼01"}}), nil
		}
	}}
	svc := NewService(gateway, nil, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "OldS", LdId: "05", RoomNo: "601"}})

	result, appErr := svc.QueryByUser(context.Background(), 1)
	require.Nil(t, appErr)
	require.NotNil(t, result)
	// 5B 楼栋不匹配被过滤；5A7楼01 楼层不符被过滤；5A6楼01 跨楼层码去重
	require.Len(t, result.Items, 2)
	assert.Equal(t, "5A6楼01", result.Items[0].Name)
	assert.Equal(t, "5A6楼02", result.Items[1].Name)
}

// TestQueryByUserJ1J3Extra 一层 J1-J3 楼栋额外查询 j1j3 位置并跨位置去重。
func TestQueryByUserJ1J3Extra(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionId string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		switch positionId {
		case "9284":
			if floorCode == "01" {
				return deviceResp([]domain.LaundryDeviceItem{{Id: 20, Name: "J1-101"}}), nil
			}
			return deviceResp([]domain.LaundryDeviceItem{{Id: 21, Name: "J1-201"}}), nil
		default: // "5269" j1j3
			if floorCode == "01" {
				return deviceResp([]domain.LaundryDeviceItem{{Id: 22, Name: "J1-102"}}), nil
			}
			return deviceResp([]domain.LaundryDeviceItem{{Id: 20, Name: "J1-101"}, {Id: 23, Name: "J1-202"}}), nil
		}
	}}
	svc := NewService(gateway, nil, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdId: "23", RoomNo: "101"}})

	result, appErr := svc.QueryByUser(context.Background(), 1)
	require.Nil(t, appErr)
	require.NotNil(t, result)
	require.Len(t, result.Items, 4)
	names := []string{result.Items[0].Name, result.Items[1].Name, result.Items[2].Name, result.Items[3].Name}
	assert.ElementsMatch(t, []string{"J1-101", "J1-102", "J1-201", "J1-202"}, names)
}

// TestQueryByUserGatewayError 上游全部失败时返回空列表而非错误。
func TestQueryByUserGatewayError(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionId string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		return nil, errors.New("upstream down")
	}}
	svc := NewService(gateway, nil, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdId: "10", RoomNo: "301"}})

	result, appErr := svc.QueryByUser(context.Background(), 1)
	require.Nil(t, appErr)
	require.NotNil(t, result)
	assert.Equal(t, 0, result.Total)
	assert.Empty(t, result.Items)
}

// TestQueryByUserNotBound 未绑定宿舍时返回未绑定错误。
func TestQueryByUserNotBound(t *testing.T) {
	svc := NewService(&stubLaundryGateway{}, nil, &stubDormRepo{err: errors.New("not found")})

	result, appErr := svc.QueryByUser(context.Background(), 1)
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeNotBound, appErr.Code)
}

// TestQueryByUserInvalidRoom 房间号非 3 位时拒绝。
func TestQueryByUserInvalidRoom(t *testing.T) {
	svc := NewService(&stubLaundryGateway{}, nil, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdId: "10", RoomNo: "30"}})

	result, appErr := svc.QueryByUser(context.Background(), 1)
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeInvalidParam, appErr.Code)
}

// TestQueryByUserUnsupportedBuilding 校区/楼栋不支持洗衣机查询时返回上游错误。
func TestQueryByUserUnsupportedBuilding(t *testing.T) {
	svc := NewService(&stubLaundryGateway{}, nil, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdId: "05", RoomNo: "301"}})

	result, appErr := svc.QueryByUser(context.Background(), 1)
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// ---------- qiekj 集成 ----------

// TestQueryByUserQiekjOnly 海尔无此楼栋（山上7号楼）时仅返回 qiekj 数据。
func TestQueryByUserQiekjOnly(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionId string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		return nil, errors.New("unused")
	}}
	qiekj := &stubQiekjGateway{queryFunc: func(ctx context.Context, shopId string, page, pageSize int) (*domain.QiekjMachineQueryResponse, error) {
		return qiekjResp([]domain.QiekjMachineItem{
			{Id: "a1", Name: "山上7号楼1号机", Status: 1},  // 无楼层标识，返回全部
			{Id: "a2", Name: "山上7号楼2号机", Status: 1},  // 同上
			{Id: "a3", Name: "山上6号楼1号机", Status: 1},  // 非本栋被过滤
			{Id: "a4", Name: "山上7号楼5楼3号机", Status: 1}, // 明确5楼，与1楼不符被过滤
		}), nil
	}}
	svc := NewService(gateway, qiekj, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdId: "07", RoomNo: "101"}})

	result, appErr := svc.QueryByUser(context.Background(), 1)
	require.Nil(t, appErr)
	require.NotNil(t, result)
	require.Len(t, result.Items, 2)
	assert.Equal(t, []DeviceVO{{Name: "山上7号楼1号机", State: 1}, {Name: "山上7号楼2号机", State: 1}}, result.Items)
}

// TestQueryByUserQiekjMerge 海尔与 qiekj 双数据源合并，按设备名去重。
func TestQueryByUserQiekjMerge(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionId string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		return deviceResp([]domain.LaundryDeviceItem{
			{Id: 1, Name: "G1栋3楼1号机", State: 2, FinishTime: "2026-08-09 10:00:00"},
			{Id: 2, Name: "G1栋3楼2号机", State: 1},
		}), nil
	}}
	qiekj := &stubQiekjGateway{queryFunc: func(ctx context.Context, shopId string, page, pageSize int) (*domain.QiekjMachineQueryResponse, error) {
		return qiekjResp([]domain.QiekjMachineItem{
			{Id: "b1", Name: "G1东边3楼", Status: 1},
			{Id: "b2", Name: "G1栋3楼2号机", Status: 1}, // 与海尔同名，去重
			{Id: "b3", Name: "G1栋3楼3号机", Status: 2}, // 非空闲 → 使用中
		}), nil
	}}
	svc := NewService(gateway, qiekj, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdId: "20", RoomNo: "301"}})

	result, appErr := svc.QueryByUser(context.Background(), 1)
	require.Nil(t, appErr)
	require.NotNil(t, result)
	require.Len(t, result.Items, 4)
	names := []string{result.Items[0].Name, result.Items[1].Name, result.Items[2].Name, result.Items[3].Name}
	assert.ElementsMatch(t, []string{"G1栋3楼1号机", "G1栋3楼2号机", "G1东边3楼", "G1栋3楼3号机"}, names)
	for _, it := range result.Items {
		if it.Name == "G1栋3楼3号机" {
			assert.Equal(t, 2, it.State) // qiekj status=2 转换为使用中
		}
	}
}

// TestQueryByUserQiekjUpstreamError qiekj 上游失败时静默降级，不影响海尔结果。
func TestQueryByUserQiekjUpstreamError(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionId string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		return deviceResp([]domain.LaundryDeviceItem{{Id: 1, Name: "G1栋3楼1号机", State: 1}}), nil
	}}
	qiekj := &stubQiekjGateway{queryFunc: func(ctx context.Context, shopId string, page, pageSize int) (*domain.QiekjMachineQueryResponse, error) {
		return nil, errors.New("qiekj down")
	}}
	svc := NewService(gateway, qiekj, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdId: "20", RoomNo: "301"}})

	result, appErr := svc.QueryByUser(context.Background(), 1)
	require.Nil(t, appErr)
	require.Len(t, result.Items, 1)
	assert.Equal(t, "G1栋3楼1号机", result.Items[0].Name)
}

// ---------- QueryByFloor ----------

// TestQueryByFloorSuccess 按楼栋聚合设备并分组楼层。
func TestQueryByFloorSuccess(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionId string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		return deviceResp([]domain.LaundryDeviceItem{
			{Id: 1, Name: "A3楼01", State: 1}, {Id: 2, Name: "A4楼01"}, {Id: 3, Name: "B1楼01"},
		}), nil
	}}
	svc := NewService(gateway, nil, &stubDormRepo{})

	result, err := svc.QueryByFloor(context.Background(), "NewS", "10")
	require.NoError(t, err)
	require.Len(t, result, 2)
	require.Len(t, result["3"], 1)
	require.Len(t, result["4"], 1)
	assert.Equal(t, "A3楼01", result["3"][0].Name)
}

// TestQueryByFloorNilData 上游返回空数据时返回空结果。
func TestQueryByFloorNilData(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionId string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		return nil, nil
	}}
	svc := NewService(gateway, nil, &stubDormRepo{})

	result, err := svc.QueryByFloor(context.Background(), "NewS", "10")
	require.NoError(t, err)
	assert.Empty(t, result)
}

// TestQueryByFloorUpstreamError 上游失败返回上游错误。
func TestQueryByFloorUpstreamError(t *testing.T) {
	gateway := &stubLaundryGateway{queryFunc: func(ctx context.Context, positionId string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		return nil, errors.New("upstream down")
	}}
	svc := NewService(gateway, nil, &stubDormRepo{})

	result, err := svc.QueryByFloor(context.Background(), "NewS", "10")
	require.Nil(t, result)
	require.Error(t, err)
	appErr, ok := err.(*apperror.AppError)
	require.True(t, ok)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// TestQueryByFloorUnsupported 校区/楼栋不支持时返回错误。
func TestQueryByFloorUnsupported(t *testing.T) {
	svc := NewService(&stubLaundryGateway{}, nil, &stubDormRepo{})

	result, err := svc.QueryByFloor(context.Background(), "Unknown", "10")
	require.Nil(t, result)
	require.Error(t, err)
}
