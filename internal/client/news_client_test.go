package client

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/domye/campus/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestNewsClientRejectsRedirectOutsideAllowedOrigins(t *testing.T) {
	var targetHit bool
	target := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetHit = true
		_, _ = w.Write([]byte("unexpected"))
	}))
	defer target.Close()

	entry := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/internal", http.StatusFound)
	}))
	defer entry.Close()

	client := NewNewsClient(testutil.NewRoutingTransport(t, entry), "")
	_, err := client.R().Get("https://news.ahut.edu.cn/redirect")

	require.Error(t, err)
	require.False(t, targetHit, "redirect target must be rejected before a connection is attempted")
}
