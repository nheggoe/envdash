package endpoint

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

var startTime = time.Now()

func NewStatusHandler(prefix string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(fmt.Sprintf("GET %s/status", prefix), serviceHealth)
	return mux
}

func serviceHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	jsonText, err := json.Marshal(NewServiceHealth())
	if err != nil {
		WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Write([]byte(jsonText))
}

type ServiceHealth struct {
	Version string        `json:"version"`
	Uptime  time.Duration `json:"uptime"`
}

func NewServiceHealth() ServiceHealth {
	return ServiceHealth{
		Version: "v1",
		Uptime:  time.Duration(time.Since(startTime).Seconds()),
	}
}
