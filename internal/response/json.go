package response

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"log/slog"
	"net/http"
)

var writeOptions []json.Options

// SetPrettyPrint configures JSON pretty printing. Call once at startup.
func SetPrettyPrint(enabled bool) {
	writeOptions = nil
	if enabled {
		writeOptions = []json.Options{jsontext.WithIndent("  ")}
	}
}

// WriteJSON writes the provided data as a JSON response with the specified HTTP
// status code to the given ResponseWriter. It sets the "Content-Type" header to
// "application/json" and can format the output as pretty-printed JSON if
// configured. Logs an error if encoding the data fails.
func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.MarshalWrite(w, data, writeOptions...); err != nil {
		slog.Error("failed to write json response", slog.Any("err", err))
	}
}
