package middleware

import (
	"envdash/internal/util"
	"net/http"
)

type MiddleWare = func(next http.Handler) http.Handler

// Chain combines multiple MiddleWare into one, applying them left to right.
//
// For example, Chain(logging, clean, auth) produces a MiddleWare that
// executes logging -> clean -> auth -> handler.
func Chain(ware ...MiddleWare) MiddleWare {
	return util.Reduce(ware, util.Compose)
}
