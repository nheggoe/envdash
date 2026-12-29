package httpx

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const DefaultTimeout = 5 * time.Second

// DecodeError associates a request body error with its HTTP status.
type DecodeError struct {
	Status  int
	Message string
}

func (e *DecodeError) Error() string { return e.Message }

// DecodeJSON reads one JSON request body.
func DecodeJSON[T any](r *http.Request) (T, *DecodeError) {
	var v T
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return v, &DecodeError{Status: http.StatusUnsupportedMediaType, Message: "Content-Type must be application/json"}
	}
	if err := json.UnmarshalRead(r.Body, &v); err != nil {
		return v, &DecodeError{Status: http.StatusBadRequest, Message: fmt.Sprintf("invalid JSON: %v", err)}
	}
	return v, nil
}
