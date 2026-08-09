// Package testutil 提供后端测试共享的构造辅助。
// 仅供 *_test.go 引用（internal 约束保证生产代码不可 import），
// 消除跨包重复的测试替身定义。
package testutil

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

// NewRoutingTransport 构造将所有出站连接重定向到 srv 的 http.Transport。
// 用于测试硬编码域名的客户端（resty 请求仍按原 URL 发出，但实际连接落在测试 server 上）。
// 支持并发调用：transport 本身可复用，t.Cleanup 关闭空闲连接。
func NewRoutingTransport(t *testing.T, srv *httptest.Server) *http.Transport {
	t.Helper()
	addr := srv.Listener.Addr().String()
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, addr)
		},
	}
	if srv.TLS != nil {
		tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}
	t.Cleanup(tr.CloseIdleConnections)
	return tr
}

// ErrRoundTripper 恒失败的上游传输（返回连接错误），用于覆盖 resty 请求出错分支。
// 支持并发调用：无共享可变状态。
type ErrRoundTripper struct{}

// RoundTrip 返回连接错误，模拟上游不可达。
func (ErrRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("dial tcp: connection refused")
}
