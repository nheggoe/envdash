package response

import (
	"encoding/json"
	"envdash/internal/util"
	"log"
	"net/http"
	"os"
	"strings"
)

var prettyPrint bool

func init() {
	val := os.Getenv("PRETTY_PRINT")
	prettyPrint = util.AnyMatch([]string{"enable", "true", "on"}, func(s string) bool {
		return strings.EqualFold(s, strings.TrimSpace(val))
	})
}

func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	enc := json.NewEncoder(w)
	if prettyPrint {
		enc.SetIndent("", "  ")
	}

	if err := enc.Encode(data); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
