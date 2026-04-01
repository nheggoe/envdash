package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// decodeResult is a generic type that holds the result of a decode operation
// and an associated error if any occurs.
type decodeResult[T any] struct {
	result T
	err    error
}

// decodeError represents an error occurring during JSON decoding with an
// associated HTTP status code and message.
type decodeError struct {
	statusCode int
	message    string
}

var _ error = (*decodeError)(nil)

func (err *decodeError) Error() string {
	return err.message
}

// decodeJSON decodes a JSON payload from an HTTP request into a generic type T
// and returns a decodeResult containing the result or an error.
func decodeJSON[T any](r *http.Request) decodeResult[T] {
	if !isJSONContentType(r) {
		return decodeResult[T]{err: &decodeError{statusCode: http.StatusUnsupportedMediaType, message: "Content-Type must be application/json"}}
	}
	var v T
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		return decodeResult[T]{err: &decodeError{statusCode: http.StatusBadRequest, message: fmt.Sprintf("invalid JSON: %v", err)}}
	}
	return decodeResult[T]{result: v}
}

// isJSONContentType checks if the Content-Type header of the given HTTP request is "application/json".
func isJSONContentType(r *http.Request) bool {
	return strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")
}
