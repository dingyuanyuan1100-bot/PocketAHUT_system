package client

import (
	"fmt"
	"net/http"
	"time"

	"github.com/domye/campus/pkg/httputil"
	laundryDomain "github.com/domye/campus/internal/laundry/domain"
	"github.com/go-resty/resty/v2"
)

const LaundryBaseURL = "https://yshz-user.haier-ioc.com"

// LaundryClient 洗衣机查询客户端
type LaundryClient struct {
	http_client *resty.Client
}

// NewLaundryClient 初始化洗衣机客户端
func NewLaundryClient(transport *http.Transport, proxyURL string) LaundryClient {
	http_client := resty.New().
		SetBaseURL(LaundryBaseURL).
		SetTimeout(httputil.DefaultHTTPTimeout).
		SetRetryCount(2).
		SetRetryWaitTime(500 * time.Millisecond).
		SetTransport(transport).
		SetHeaders(map[string]string{
			"Content-Type": "application/json",
			"Accept":       "application/json",
			"User-Agent":   "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36",
		})

	httputil.SetProxyFromEnv(http_client, proxyURL)

	return LaundryClient{http_client: http_client}
}

// QueryLaundryDevices 查询洗衣机设备列表
// floorCode 为空字符串时查询所有楼层
func (c LaundryClient) QueryLaundryDevices(positionId string, page, pageSize int, floorCode string) (*laundryDomain.LaundryDeviceQueryResponse, error) {
	reqBody := laundryDomain.LaundryDeviceQueryRequest{
		PositionId:   positionId,
		CategoryCode: "00",
		Page:         page,
		FloorCode:    floorCode,
		PageSize:     pageSize,
	}

	var result laundryDomain.LaundryDeviceQueryResponse
	resp, err := c.http_client.R().
		SetHeader("Content-Type", "application/json").
		SetBody(&reqBody).
		SetResult(&result).
		Post("/position/deviceDetailPage")

	if err != nil {
		return nil, fmt.Errorf("请求洗衣机列表失败: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("请求洗衣机列表失败, 状态码: %d", resp.StatusCode())
	}

	return &result, nil
}
