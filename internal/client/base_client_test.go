package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBaseClientNewRequestAppliesOptions(t *testing.T) {
	var gotCookies, gotQuery, gotForm map[string]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCookies = map[string]string{}
		for _, c := range r.Cookies() {
			gotCookies[c.Name] = c.Value
		}
		gotQuery = map[string]string{}
		for k := range r.URL.Query() {
			gotQuery[k] = r.URL.Query().Get(k)
		}
		gotForm = map[string]string{}
		_ = r.ParseForm()
		for k := range r.PostForm {
			gotForm[k] = r.PostForm.Get(k)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	c := NewBaseClient(newTestRestyClient(server.URL))

	type respStruct struct {
		OK bool `json:"ok"`
	}
	var result respStruct
	req := c.NewRequest(context.Background(),
		WithCookies(map[string]string{"session": "abc"}),
		WithQuery(map[string]string{"q": "1"}),
		WithForm(map[string]string{"f": "2"}),
		WithResult(&result),
	)
	_, err := doByMethod(req, http.MethodPost, "/x")
	require.NoError(t, err)
	require.Equal(t, "abc", gotCookies["session"])
	require.Equal(t, "1", gotQuery["q"])
	require.Equal(t, "2", gotForm["f"])
	require.True(t, result.OK)
}

func TestBaseClientNewRequestAllowsExtraHeadersBeforeDispatch(t *testing.T) {
	var gotAuth, gotSign string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("FlySource-Auth")
		gotSign = r.Header.Get("FlySource-sign")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	c := NewBaseClient(newTestRestyClient(server.URL))
	req := c.NewRequest(context.Background(), WithQuery(map[string]string{"p": "v"}))
	req.SetHeader("FlySource-Auth", "bearer tok")
	req.SetHeader("FlySource-sign", "sig")
	_, err := doByMethod(req, http.MethodGet, "/y")
	require.NoError(t, err)
	require.Equal(t, "bearer tok", gotAuth)
	require.Equal(t, "sig", gotSign)
}
