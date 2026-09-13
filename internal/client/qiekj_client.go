package client

import (
	"context"
	"fmt"
	"net/http"

	laundryDomain "github.com/domye/campus/internal/laundry/domain"
	"github.com/domye/campus/pkg/httputil"
)

// QiekjBaseURL qiekj 洗衣机平台地址
const QiekjBaseURL = "https://userapi.qiekj.com"

// QiekjMachinePath 机器查询路径（上游路径本身带双斜杠，须保持一致）
const QiekjMachinePath = "//machineModel/near/machines"

// QiekjClient qiekj 洗衣机查询客户端。
// 并发安全：底层 *resty.Client 支持并发调用。
type QiekjClient struct {
	BaseClient
}

// NewQiekjClient 初始化 qiekj 客户端（无需 token，表单编码）。
func NewQiekjClient(transport *http.Transport, proxyURL string) QiekjClient {
	httpClient := httputil.NewRestyClient(QiekjBaseURL, transport, proxyURL, map[string]string{
		"Accept": "application/json",
	})

	return QiekjClient{BaseClient: NewBaseClient(httpClient)}
}

// QueryMachines 查询某 shopID 片区下的机器列表。
// pageSize 建议传足够大的值（片区最多 130+ 台）一次拉全量。
func (c QiekjClient) QueryMachines(ctx context.Context, shopID string, page, pageSize int) (*laundryDomain.QiekjMachineQueryResponse, error) {
	reqBody := laundryDomain.QiekjMachineQueryRequest{
		ShopID:        shopID,
		MachineTypeID: laundryDomain.QiekjMachineTypeID,
		PageSize:      pageSize,
		Page:          page,
	}

	var result laundryDomain.QiekjMachineQueryResponse
	req := c.NewRequest(ctx,
		WithHeaders(map[string]string{"Content-Type": "application/x-www-form-urlencoded"}),
		WithForm(map[string]string{
			"shopId":        reqBody.ShopID,
			"machineTypeId": reqBody.MachineTypeID,
			"pageSize":      fmt.Sprintf("%d", reqBody.PageSize),
			"page":          fmt.Sprintf("%d", reqBody.Page),
		}),
		WithResult(&result),
	)
	httputil.AllowExplicitTransportRetry(req)
	resp, err := req.Post(QiekjMachinePath)

	if err != nil {
		return nil, fmt.Errorf("请求 qiekj 机器列表失败: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("请求 qiekj 机器列表失败, 状态码: %d", resp.StatusCode())
	}

	// 上游 HTTP 200 但业务失败时，code 非 0，禁止把错误数据当成功返回
	if result.Code != 0 {
		return nil, fmt.Errorf("请求 qiekj 机器列表失败, 业务错误码: %d: %s", result.Code, result.Msg)
	}

	return &result, nil
}
