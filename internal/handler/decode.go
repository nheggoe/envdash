package handler

import (
	"encoding/json"
	"net/http"
)

type decodeResult[T any] struct {
	result T
	err    error
}

func decodeJSON[T any](r *http.Request) decodeResult[T] {
	var v T
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		return decodeResult[T]{err: err}
	}
	return decodeResult[T]{result: v}
}
