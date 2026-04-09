package client

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "force refresh testdata fixtures from live APIs")

// fixtureProxy returns an httptest.Server that acts as a recording proxy.
// On hit it serves the stored fixture; on miss (or -update) it forwards
// to upstream, saves the response as a fixture, and serves it back.
func fixtureProxy(t *testing.T, prefix, upstream string) *httptest.Server {
	t.Helper()
	dir := filepath.Join("testdata", "fixtures")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := prefix + "_" + fixtureKey(r)
		path := filepath.Join(dir, key+".json")

		if !*update {
			if data, err := os.ReadFile(path); err == nil {
				w.Header().Set("Content-Type", "application/json")
				w.Write(data)
				return
			}
		}

		upstreamURL := strings.TrimRight(upstream, "/") + r.URL.String()
		req, err := http.NewRequestWithContext(r.Context(), r.Method, upstreamURL, nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		for k, v := range r.Header {
			if k == "Accept-Encoding" {
				continue
			}
			req.Header[k] = v
		}

		res, err := http.DefaultClient.Do(req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer res.Body.Close()

		body, err := io.ReadAll(res.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}

		if res.StatusCode == http.StatusOK {
			os.WriteFile(path, prettyJSON(body), 0644)
		}

		w.Header().Set("Content-Type", res.Header.Get("Content-Type"))
		w.WriteHeader(res.StatusCode)
		w.Write(body)
	}))
}

func fixtureKey(r *http.Request) string {
	raw := r.URL.Path
	if r.URL.RawQuery != "" {
		raw += "?" + r.URL.RawQuery
	}

	// Sanitize into a readable filename
	replacer := strings.NewReplacer("/", "_", "?", "_", "&", "_", "=", "_", ",", "_", ".", "_")
	key := strings.Trim(replacer.Replace(raw), "_")

	// Truncate long keys and add a hash suffix for uniqueness
	if len(key) > 80 {
		hash := fmt.Sprintf("%x", sha256.Sum256([]byte(raw)))
		key = key[:80] + "_" + hash[:8]
	}
	return key
}

func prettyJSON(data []byte) []byte {
	var buf bytes.Buffer
	if err := json.Indent(&buf, data, "", "  "); err != nil {
		return data
	}
	buf.WriteByte('\n')
	return buf.Bytes()
}
