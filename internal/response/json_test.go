package response

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWriteJSONFormatting(t *testing.T) {
	t.Cleanup(func() { SetPrettyPrint(false) })
	data := struct {
		Items []string           `json:"items"`
		Rates map[string]float64 `json:"rates"`
	}{}

	for _, tc := range []struct {
		pretty bool
		want   string
	}{
		{false, `{"items":[],"rates":{}}`},
		{true, `{
  "items": [],
  "rates": {}
}`},
	} {
		SetPrettyPrint(tc.pretty)
		rec := httptest.NewRecorder()
		WriteJSON(rec, http.StatusCreated, data)
		require.Equal(t, http.StatusCreated, rec.Code)
		require.Equal(t, "application/json", rec.Header().Get("Content-Type"))
		require.Equal(t, tc.want, rec.Body.String())
	}
}
