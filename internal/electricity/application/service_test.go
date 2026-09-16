package application

import (
	"context"
	"errors"
	"testing"
	"time"

	elecDomain "github.com/domye/campus/internal/electricity/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/dbutil"
	dormDB "github.com/domye/campus/storage/database/dorm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------- 测试替身 ----------

type stubDormRepo struct {
	binding *dormDB.DormBinding
	err     error
}

func (s *stubDormRepo) GetDormBindingByUserID(ctx context.Context, userID int) (*dormDB.DormBinding, error) {
	return s.binding, s.err
}
func (s *stubDormRepo) CreateDormBinding(ctx context.Context, binding *dormDB.DormBinding) error {
	return nil
}
func (s *stubDormRepo) UpsertDormBinding(ctx context.Context, binding *dormDB.DormBinding) error {
	return nil
}
func (s *stubDormRepo) UpdateDormBinding(ctx context.Context, binding *dormDB.DormBinding) error {
	return nil
}
func (s *stubDormRepo) DeleteDormBinding(ctx context.Context, userID int) error { return nil }

// slowGateway 模拟上游挂起：ElectricityRequest 阻塞到 ctx 取消。
type slowGateway struct{}

func (g *slowGateway) ElectricityRequest(ctx context.Context, userID int, method, path string, body map[string]string, result any) error {
	<-time.After(10 * time.Second)
	return nil
}
func (g *slowGateway) GetRoomChargeInfo(ctx context.Context, userID int, xiaoqu, ldID, roomNo, etype string) (*elecDomain.ElectricityRoomInfo, error) {
	return nil, nil
}
func (g *slowGateway) CreateIMSOrder(ctx context.Context, userID int, amt float64, xiaoqu, roomID string) (string, error) {
	return "", nil
}
func (g *slowGateway) GetWeChatPayURL(ctx context.Context, userID int, orderNo string) (string, error) {
	return "", nil
}
func (g *slowGateway) GetChargeOrderStatus(ctx context.Context, userID int, orderNo string) (string, error) {
	return "", nil
}
func (g *slowGateway) GetChargeOrderDetail(ctx context.Context, userID int, orderNo string) (*elecDomain.PayHistoryDetailData, error) {
	return nil, nil
}

// fastGateway 正常返回余额数据。
type fastGateway struct{}

func (g *fastGateway) ElectricityRequest(ctx context.Context, userID int, method, path string, body map[string]string, result any) error {
	if r, ok := result.(*elecDomain.ElectricityBalanceResponse); ok {
		r.Code = 0
		r.Data = &elecDomain.ElectricityBalanceData{RemainAmp: 12.5}
	}
	return nil
}
func (g *fastGateway) GetRoomChargeInfo(ctx context.Context, userID int, xiaoqu, ldID, roomNo, etype string) (*elecDomain.ElectricityRoomInfo, error) {
	return nil, nil
}
func (g *fastGateway) CreateIMSOrder(ctx context.Context, userID int, amt float64, xiaoqu, roomID string) (string, error) {
	return "", nil
}
func (g *fastGateway) GetWeChatPayURL(ctx context.Context, userID int, orderNo string) (string, error) {
	return "", nil
}
func (g *fastGateway) GetChargeOrderStatus(ctx context.Context, userID int, orderNo string) (string, error) {
	return "", nil
}
func (g *fastGateway) GetChargeOrderDetail(ctx context.Context, userID int, orderNo string) (*elecDomain.PayHistoryDetailData, error) {
	return nil, nil
}

// ---------- 测试用例 ----------

// TestGetBalanceByUserTimeout 上游挂起时，业务层在 queryTimeout 内返回超时错误而非无限阻塞。
func TestGetBalanceByUserTimeout(t *testing.T) {
	svc := &Service{
		client:       &slowGateway{},
		dormRepo:     &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "x", LdID: "l", RoomNo: "301"}},
		queryTimeout: 100 * time.Millisecond,
	}

	start := time.Now()
	result, appErr := svc.GetBalanceByUser(context.Background(), 1)
	elapsed := time.Since(start)

	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
	// 兜底必须显著早于 slowGateway 的 10s 阻塞
	assert.Less(t, elapsed, 5*time.Second)
}

// TestGetBalanceByUserSuccess 正常路径：两个并发查询返回合并余额。
func TestGetBalanceByUserSuccess(t *testing.T) {
	svc := &Service{
		client:       &fastGateway{},
		dormRepo:     &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "x", LdID: "l", RoomNo: "301"}},
		queryTimeout: time.Second,
	}

	result, appErr := svc.GetBalanceByUser(context.Background(), 1)
	require.NotNil(t, result)
	require.Nil(t, appErr)
	assert.Equal(t, 12.5, result.AirRemainAmp)
	assert.Equal(t, 12.5, result.RoomRemainAmp)
}

// TestGetBalanceByUserNotBound 未绑定时返回未绑定错误。
func TestGetBalanceByUserNotBound(t *testing.T) {
	svc := &Service{
		client:       &fastGateway{},
		dormRepo:     &stubDormRepo{err: dbutil.ErrNotFound},
		queryTimeout: time.Second,
	}

	result, appErr := svc.GetBalanceByUser(context.Background(), 1)
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeNotBound, appErr.Code)
}

// TestGetBalanceByUserDBError 查询绑定本身失败时返回 DBError，不得误报「请先绑定宿舍」。
func TestGetBalanceByUserDBError(t *testing.T) {
	svc := &Service{
		client:       &fastGateway{},
		dormRepo:     &stubDormRepo{err: errors.New("db down")},
		queryTimeout: time.Second,
	}

	result, appErr := svc.GetBalanceByUser(context.Background(), 1)
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeDBError, appErr.Code)
}
