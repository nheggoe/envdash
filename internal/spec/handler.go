package spec

import (
	_ "embed"
	"log/slog"
	"net/http"
	"strings"

	"envdash/internal/httpx"
)

const Endpoint = "/spec"

const openAPIFile = "/openapi.yaml"

//go:embed openapi-ui.html
var referenceHTML []byte

//go:embed openapi.yaml
var openapiSpec []byte

func NewHandler(prefix, baseURL string) http.Handler {
	mux := http.NewServeMux()
	path := prefix + Endpoint

	fullBaseURL := baseURL + prefix
	spec := setupServerURL(fullBaseURL)
	html := strings.Replace(string(referenceHTML), "OPENAPI_SPEC_URL", fullBaseURL+Endpoint+openAPIFile, 1)

	mux.HandleFunc(path+"/{$}", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			serveHTML(w, []byte(html))
		default:
			httpx.WriteError(w, http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc(path+openAPIFile+"/{$}", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			serveOpenAPISpec(w, []byte(spec))
		default:
			httpx.WriteError(w, http.StatusMethodNotAllowed)
		}
	})

	return mux
}

func setupServerURL(baseURL string) string {
	return strings.Replace(string(openapiSpec), "http://localhost:8080", baseURL, 1)
}

func serveHTML(w http.ResponseWriter, html []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(html); err != nil {
		slog.Error("failed to serve api reference", slog.Any("err", err))
	}
}

func serveOpenAPISpec(w http.ResponseWriter, spec []byte) {
	w.Header().Set("Content-Type", "text/yaml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(spec); err != nil {
		slog.Error("failed to serve openapi spec", slog.Any("err", err))
	}
}
