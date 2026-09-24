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

// QiekjMachinePath 机器查询路径
const QiekjMachinePath = "/appointNew/near/newMachines"

// QiekjClient qiekj 洗衣机查询客户端。
// 并发安全：底层 *resty.Client 支持并发调用。
type QiekjClient struct {
	BaseClient
}

// NewQiekjClient 初始化 qiekj 客户端（无需 token，表单编码）。
func NewQiekjClient(transport *http.Transport, proxyURL string) QiekjClient {
	httpClient := httputil.NewRestyClient(QiekjBaseURL, transport, proxyURL, map[string]string{
		"Accept": mimeJSON,
	})

	return QiekjClient{BaseClient: NewBaseClient(httpClient)}
}

// QueryMachines 查询某 shopID 片区下的机器列表。
func (c QiekjClient) QueryMachines(ctx context.Context, shopID string, goodsPage, pageSize int) (*laundryDomain.QiekjMachineQueryResponse, error) {
	reqBody := laundryDomain.QiekjMachineQueryRequest{
		ShopID:        shopID,
		MachineTypeID: laundryDomain.QiekjMachineTypeID,
		OrgID:         laundryDomain.QiekjOrgID,
		GoodsPage:     goodsPage,
		PageSize:      pageSize,
	}

	var result laundryDomain.QiekjMachineQueryResponse
	req := c.NewRequest(ctx,
		WithHeaders(map[string]string{"Content-Type": mimeForm}),
		WithForm(map[string]string{
			"shopId":        reqBody.ShopID,
			"machineTypeId": reqBody.MachineTypeID,
			"orgId":         fmt.Sprintf("%d", reqBody.OrgID),
			"goodsPage":     fmt.Sprintf("%d", reqBody.GoodsPage),
			"pageSize":      fmt.Sprintf("%d", reqBody.PageSize),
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
