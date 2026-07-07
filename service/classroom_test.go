package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/domye/campus/client"
	"github.com/domye/campus/types"
	"github.com/stretchr/testify/require"
)

func newClassroomServiceWithProxy(t *testing.T, handler http.HandlerFunc) *ClassroomService {
	t.Helper()
	ensureServiceTestConfig(t)

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	proxyURL, err := url.Parse(server.URL)
	require.NoError(t, err)

	c := client.NewClassroomClient(&http.Transport{
		Proxy: http.ProxyURL(proxyURL),
	})
	return &ClassroomService{client: c}
}

func writeClassroomResponse(t *testing.T, w http.ResponseWriter, rows []types.ExternalClassroomRow) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	require.NoError(t, json.NewEncoder(w).Encode(types.ExternalClassroomResponse{
		Total: len(rows),
		Rows:  rows,
	}))
}

func TestClassroomQueryFreeRejectsInvalidTimeSlotBeforeCallingClient(t *testing.T) {
	svc := NewClassroomService(client.ClassroomClient{})

	rows, err := svc.QueryFree(&types.ClassroomFreeRequest{TimeSlot: "2-3"})

	require.Nil(t, rows)
	require.NotNil(t, err)
	require.Contains(t, err.Message, "不支持的 timeSlot")
}

func TestClassroomQueryFreePassesSimpleSlotAndSimplifiesRows(t *testing.T) {
	var query url.Values
	svc := newClassroomServiceWithProxy(t, func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.Query()
		writeClassroomResponse(t, w, []types.ExternalClassroomRow{
			{ZWS: "42", JSMC: "教一101", TimeSlots: map[string]int{"01": 0}},
		})
	})

	rows, err := svc.QueryFree(&types.ClassroomFreeRequest{
		XQMC:      "秀山",
		LHMC:      "教一",
		QueryDate: "2026-07-05",
		TimeSlot:  "1-2",
		ZWS:       30,
	})

	require.Nil(t, err)
	require.Equal(t, "秀山", query.Get("XQMC"))
	require.Equal(t, "教一", query.Get("LHMC"))
	require.Equal(t, "2026-07-05", query.Get("queryDate"))
	require.Equal(t, "1-2", query.Get("timeSlot"))
	require.Equal(t, "30", query.Get("ZWS"))
	require.Equal(t, []types.ClassroomRow{{ZWS: "42", JSMC: "教一101"}}, rows)
}

func TestClassroomQueryFreeConvertsCompoundSlotAndFiltersOccupiedPeriods(t *testing.T) {
	var query url.Values
	svc := newClassroomServiceWithProxy(t, func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.Query()
		writeClassroomResponse(t, w, []types.ExternalClassroomRow{
			{ZWS: "20", JSMC: "教一101", TimeSlots: map[string]int{"03": 0, "04": 0}},
			{ZWS: "30", JSMC: "教一102", TimeSlots: map[string]int{"03": 1, "04": 0}},
			{ZWS: "40", JSMC: "教一103", TimeSlots: map[string]int{"03": 0, "04": 2}},
		})
	})

	rows, err := svc.QueryFree(&types.ClassroomFreeRequest{
		XQMC:      "秀山",
		LHMC:      "教一",
		QueryDate: "2026-07-05",
		TimeSlot:  "1-4",
	})

	require.Nil(t, err)
	require.Equal(t, "1-2", query.Get("timeSlot"))
	require.Equal(t, []types.ClassroomRow{{ZWS: "20", JSMC: "教一101"}}, rows)
}

func TestClassroomQueryFreeReturnsClientError(t *testing.T) {
	svc := newClassroomServiceWithProxy(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	rows, err := svc.QueryFree(&types.ClassroomFreeRequest{TimeSlot: "1-2"})

	require.Nil(t, rows)
	require.NotNil(t, err)
	require.Contains(t, err.Message, "查询空教室失败")
}
