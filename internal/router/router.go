package router

import (
	"envdash/internal/config"
	"envdash/internal/endpoint"
	"fmt"
	"net/http"
)

const prefix = "/envdash/v1"

func New(cfg config.Config) http.Handler {
	mux := http.NewServeMux()
	mux.Handle(fmt.Sprintf("%s/status", prefix), endpoint.NewStatusHandler(prefix))
	return mux
}
