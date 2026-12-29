package middleware

import (
	"bytes"
	"encoding/json/v2"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRequestLogsOnPanic(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	t.Cleanup(func() { slog.SetDefault(previous) })
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))

	handler := Chain(SetRequestID, Logging, Recover)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	}))
	req := httptest.NewRequest(http.MethodDelete, "/api/auth/private-key/?token=private-token", nil)
	req.Header.Set("X-Request-ID", "test-id")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.NotContains(t, logs.String(), "private-key")
	require.NotContains(t, logs.String(), "private-token")

	lines := bytes.Split(bytes.TrimSpace(logs.Bytes()), []byte("\n"))
	require.Len(t, lines, 3)
	var records [3]map[string]any
	for i, line := range lines {
		require.NoError(t, json.Unmarshal(line, &records[i]))
		require.Equal(t, "test-id", records[i]["request_id"])
	}
	require.Equal(t, "/api/auth/[redacted]", records[0]["path"])
	require.Equal(t, "ERROR", records[1]["level"])
	require.Equal(t, "boom", records[1]["err"])
	require.NotEmpty(t, records[1]["stack"])
	require.Equal(t, float64(http.StatusInternalServerError), records[2]["status"])
}
