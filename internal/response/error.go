package response

import (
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
	WriteJSON(w, status, APIError{
		Status:  status,
		Error:   http.StatusText(status),
		Message: strings.Join(msg, " "),
	})
}
