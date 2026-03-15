package middleware

import (
	"envdash/internal/util"
	"net/http"
)

type MiddleWare = func(h http.Handler) http.Handler

func Chain(ware ...MiddleWare) MiddleWare {
	return util.Reduce(ware, util.Pipe)
}
