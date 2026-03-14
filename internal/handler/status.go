package handler

import (
	"envdash/internal/response"
	"fmt"
	"net/http"
	"time"
)

var startTime = time.Now()

func NewStatusHandler(prefix string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(fmt.Sprintf("GET %s/status", prefix), serviceHealth)
	mux.HandleFunc(fmt.Sprintf("%s/status", prefix), func(w http.ResponseWriter, r *http.Request) { response.WriteError(w, http.StatusMethodNotAllowed, "") })
	return mux
}

func serviceHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	//writeJSON(w, http.StatusOK, NewServiceHealth())
}

func NewServiceHealth() ServiceHealth {
	return ServiceHealth{
		Version: "v1",
		Uptime:  time.Duration(time.Since(startTime).Seconds()),
	}
}
