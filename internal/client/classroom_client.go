package client

import (
	"context"
	"fmt"
	"net/http"

	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/httputil"
	classroomDomain "github.com/domye/campus/internal/classroom/domain"
)

const ClassroomBaseURL = "http://ahut.classroom.webpro.ltd"

// ClassroomClient 空教室查询客户端
type ClassroomClient struct {
	BaseClient
}

// NewClassroomClient 初始化空教室查询客户端
func NewClassroomClient(transport *http.Transport, proxyURL string) ClassroomClient {
	httpClient := httputil.NewRestyClient(ClassroomBaseURL, transport, proxyURL, map[string]string{
		"User-Agent": constants.UA,
	})

	return ClassroomClient{BaseClient: NewBaseClient(httpClient)}
}

// QueryFree 查询空教室
func (c ClassroomClient) QueryFree(req *classroomDomain.ClassroomFreeRequest) (*classroomDomain.ExternalClassroomResponse, error) {
	var result classroomDomain.ExternalClassroomResponse

	resp, err := c.NewRequest(context.Background(),
		WithQuery(map[string]string{
			"XQMC":      req.XQMC,
			"LHMC":      req.LHMC,
			"queryDate": req.QueryDate,
			"timeSlot":  req.TimeSlot,
			"ZWS":       fmt.Sprintf("%d", req.ZWS),
		}),
		WithResult(&result),
	).Get("/prod-api/system/info/free")

	if err != nil {
		return nil, fmt.Errorf("请求空教室数据失败: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("请求空教室数据失败, 状态码: %d", resp.StatusCode())
	}

	return &result, nil
}
