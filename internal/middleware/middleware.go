package middleware

import (
	"envdash/internal/util"
	"net/http"
)

type MiddleWare = func(h http.Handler) http.Handler

// Chain combines multiple MiddleWare into one, applying them left to right.
//
// For example, Chain(logging, clean, auth) produces a MiddleWare that
// executes logging -> auth -> cors -> handler.
func Chain(ware ...MiddleWare) MiddleWare {
	return util.Reduce(ware, util.Compose)
}
