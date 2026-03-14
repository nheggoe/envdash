package router

import (
	"envdash/internal/config"
	"envdash/internal/handler"
	"fmt"
	"net/http"
)

const prefix = "/envdash/v1"

func New(cfg config.Config) http.Handler {
	mux := http.NewServeMux()
	mux.Handle(fmt.Sprintf("%s/status", prefix), handler.NewStatusHandler(prefix))
	return mux
}
