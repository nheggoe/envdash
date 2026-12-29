package response

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
)

type APIError struct {
	Status  int    `json:"status"`
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// WriteError sends a JSON response with the specified HTTP status code and
// error message(s) to the client.
func WriteError(w http.ResponseWriter, status int, msg ...string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	apiErr := APIError{
		Status:  status,
		Error:   http.StatusText(status),
		Message: strings.Join(msg, " "),
	}

	if err := json.NewEncoder(w).Encode(apiErr); err != nil {
		slog.Error("failed to write error", slog.Any("err", err))
	}
}
