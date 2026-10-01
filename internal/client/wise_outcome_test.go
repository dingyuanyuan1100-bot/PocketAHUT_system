package client

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	wiseDomain "github.com/domye/campus/internal/wise/domain"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/operationoutcome"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// TestNewWiseClientHasTimeout wise 客户端必须自带超时。
// 回归：NoRedirectClient 刻意不设 Timeout（靠调用方 ctx 兜底），而 wise handler 传的是
// 无 deadline 的 c.Request.Context()，上游挂起时 handler 协程会被长期占用。
func TestNewWiseClientHasTimeout(t *testing.T) {
	c := NewWiseClient(&http.Transport{})

	require.Equal(t, httputil.DefaultHTTPTimeout, c.httpClient.Timeout)
}

func TestWiseStartOrderDispatchFailureIsEffectUnknown(t *testing.T) {
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		assert.Equal(t, "/api/userApp/purse/selected/startOrder", r.URL.Path)
		return nil, errors.New("connection lost after dispatch")
	})
	client := WiseClient{httpClient: &http.Client{Transport: transport}}

	_, err := client.StartOrder(context.Background(), &wiseDomain.StartOrderRequest{}, map[string]string{"User": "x"})

	require.Error(t, err)
	assert.True(t, operationoutcome.IsEffectUnknown(err))
}

func TestWiseReadFailureIsNotEffectUnknown(t *testing.T) {
	client := WiseClient{httpClient: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("network down")
	})}}

	_, err := client.QueryOrderList(context.Background(), map[string]string{"User": "x"})

	require.Error(t, err)
	assert.False(t, operationoutcome.IsEffectUnknown(err))
}

func TestWiseStartOrderBusinessFailureIsNotEffectUnknown(t *testing.T) {
	client := WiseClient{httpClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{"code":123,"msg":"rejected","data":null}`)),
			Request:    r,
		}, nil
	})}}

	_, err := client.StartOrder(context.Background(), &wiseDomain.StartOrderRequest{}, nil)

	require.Error(t, err)
	assert.False(t, operationoutcome.IsEffectUnknown(err))
	var apiErr *wiseDomain.WiseAPIError
	assert.ErrorAs(t, err, &apiErr)
}

func TestWiseStartOrderMissingSerialIsEffectUnknown(t *testing.T) {
	client := WiseClient{httpClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{"code":0,"msg":"ok","data":{"Serial":""}}`)),
			Request:    r,
		}, nil
	})}}

	_, err := client.StartOrder(context.Background(), &wiseDomain.StartOrderRequest{}, nil)

	require.Error(t, err)
	assert.True(t, operationoutcome.IsEffectUnknown(err))
}
