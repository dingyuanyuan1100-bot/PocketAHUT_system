package httputil

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestNewRestyClient(t *testing.T) {
	client := NewRestyClient("https://example.com", nil, "", nil)

	if client.BaseURL != "https://example.com" {
		t.Errorf("BaseURL = %q, want %q", client.BaseURL, "https://example.com")
	}
	if got := client.GetClient().Timeout; got != DefaultHTTPTimeout {
		t.Errorf("Timeout = %v, want %v", got, DefaultHTTPTimeout)
	}
}

// TestNewRestyClientWithTransport nil transport 不 panic，非 nil transport 正常设置。
func TestNewRestyClientWithTransport(t *testing.T) {
	tr := &http.Transport{}
	client := NewRestyClient("", tr, "", nil)
	if client.GetClient().Transport != tr {
		t.Error("transport 未设置")
	}
}

// TestNewRestyClientDoesNotReplayPOSTAfterUncertainTransportFailure is the
// regression oracle for externally visible side effects. The server receives
// the POST and then drops the connection before a response is observable. The
// client must not infer that the operation was unapplied and replay it.
func TestNewRestyClientDoesNotReplayPOSTAfterUncertainTransportFailure(t *testing.T) {
	var received atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received.Add(1)
		hijacker, ok := w.(http.Hijacker)
		if !ok {
			t.Fatal("test server does not support hijacking")
		}
		conn, _, err := hijacker.Hijack()
		if err != nil {
			t.Fatalf("hijack: %v", err)
		}
		_ = conn.Close()
	}))
	defer server.Close()

	client := NewRestyClient(server.URL, nil, "", nil)
	_, err := client.R().SetBody(`{"mutation":"applied-before-disconnect"}`).Post("/mutation")
	if err == nil {
		t.Fatal("expected transport error after server closes connection")
	}
	if got := received.Load(); got != 1 {
		t.Fatalf("POST was replayed after uncertain transport failure: received=%d, want=1", got)
	}
}

func TestNewRestyClientRetriesGETAfterTransportFailure(t *testing.T) {
	var received atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received.Add(1)
		hijacker, ok := w.(http.Hijacker)
		if !ok {
			t.Fatal("test server does not support hijacking")
		}
		conn, _, err := hijacker.Hijack()
		if err != nil {
			t.Fatalf("hijack: %v", err)
		}
		_ = conn.Close()
	}))
	defer server.Close()

	client := NewRestyClient(server.URL, nil, "", nil)
	_, err := client.R().Get("/query")
	if err == nil {
		t.Fatal("expected transport error after server closes connection")
	}
	if got := received.Load(); got != int32(DefaultRetryCount+1) {
		t.Fatalf("GET attempts=%d, want=%d", got, DefaultRetryCount+1)
	}
}

func TestExplicitTransportRetryAllowsReadOnlyPOSTQuery(t *testing.T) {
	var received atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received.Add(1)
		hijacker, ok := w.(http.Hijacker)
		if !ok {
			t.Fatal("test server does not support hijacking")
		}
		conn, _, err := hijacker.Hijack()
		if err != nil {
			t.Fatalf("hijack: %v", err)
		}
		_ = conn.Close()
	}))
	defer server.Close()

	client := NewRestyClient(server.URL, nil, "", nil)
	req := client.R().SetBody(`{"query":"read-only"}`)
	AllowExplicitTransportRetry(req)
	_, err := req.Post("/query")
	if err == nil {
		t.Fatal("expected transport error after server closes connection")
	}
	if got := received.Load(); got != int32(DefaultRetryCount+1) {
		t.Fatalf("explicit read-only POST attempts=%d, want=%d", got, DefaultRetryCount+1)
	}
}
