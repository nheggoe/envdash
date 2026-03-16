package response

import (
	"encoding/json"
	"envdash/internal/util"
	"log/slog"
	"net/http"
	"os"
	"strings"
)

var prettyPrint bool

func init() {
	val := os.Getenv("PRETTY_PRINT")
	prettyPrint = util.AnyMatch([]string{"enable", "true", "on"}, func(s string) bool {
		return strings.EqualFold(s, strings.TrimSpace(val))
	})
}

// WriteJSON writes the provided data as a JSON response with the specified HTTP
// status code to the given ResponseWriter. It sets the "Content-Type" header to
// "application/json" and can format the output as pretty-printed JSON if
// configured. Logs an error if encoding the data fails.
func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	enc := json.NewEncoder(w)
	if prettyPrint {
		enc.SetIndent("", "  ")
	}

	if err := enc.Encode(data); err != nil {
		slog.Error("failed to write json response", "err", err)
	}
}
