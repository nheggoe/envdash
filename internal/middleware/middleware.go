package middleware

import (
	"envdash/internal/util"
	"net/http"
)

type Middleware = func(next http.Handler) http.Handler

// Chain combines multiple Middleware into one, applying them left to right.
//
// For example, Chain(logging, clean, auth) produces a Middleware that
// executes logging -> clean -> auth -> handler.
func Chain(ware ...Middleware) Middleware {
	return util.Reduce(ware, util.Compose)
}
