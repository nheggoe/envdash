package endpoint

import (
	"encoding/json"
	"net/http"
)

type APIError struct {
	Status  int    `json:"status"`
	Error   string `json:"error"`
	Message string `json:"message"`
}

func WriteError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(APIError{
		Status:  status,
		Error:   http.StatusText(status),
		Message: msg,
	})
}
