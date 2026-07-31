package client

import (
	"fmt"
	"net/http"
	"time"

	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/httputil"
	classroomDomain "github.com/domye/campus/internal/classroom/domain"
	"github.com/go-resty/resty/v2"
)

const ClassroomBaseURL = "http://ahut.classroom.webpro.ltd"

// ClassroomClient 空教室查询客户端
type ClassroomClient struct {
	httpClient *resty.Client
}

// NewClassroomClient 初始化空教室查询客户端
func NewClassroomClient(transport *http.Transport, proxyURL string) ClassroomClient {
	httpClient := resty.New().
		SetBaseURL(ClassroomBaseURL).
		SetTimeout(httputil.DefaultHTTPTimeout).
		SetRetryCount(2).
		SetRetryWaitTime(500 * time.Millisecond).
		SetTransport(transport).
		SetHeaders(map[string]string{
			"User-Agent": constants.UA,
		})

	httputil.SetProxyFromEnv(httpClient, proxyURL)

	return ClassroomClient{httpClient: httpClient}
}

// QueryFree 查询空教室
func (c ClassroomClient) QueryFree(req *classroomDomain.ClassroomFreeRequest) (*classroomDomain.ExternalClassroomResponse, error) {
	var result classroomDomain.ExternalClassroomResponse

	resp, err := c.httpClient.R().
		SetQueryParam("XQMC", req.XQMC).
		SetQueryParam("LHMC", req.LHMC).
		SetQueryParam("queryDate", req.QueryDate).
		SetQueryParam("timeSlot", req.TimeSlot).
		SetQueryParam("ZWS", fmt.Sprintf("%d", req.ZWS)).
		SetResult(&result).
		Get("/prod-api/system/info/free")

	if err != nil {
		return nil, fmt.Errorf("请求空教室数据失败: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("请求空教室数据失败, 状态码: %d", resp.StatusCode())
	}

	return &result, nil
}
