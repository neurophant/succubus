// SPDX-License-Identifier: MIT

package server

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/neurophant/succubus/internal/metrics"
)

// jsonType is the content type of the statistics of the run.
const jsonType = "application/json; charset=utf-8"

// newManagement returns the handler of the listener that reports about the run: the health
// of the run, its metrics for Prometheus and its statistics in JSON — and nothing else:
// every other path is not found.
func newManagement(m *metrics.Metrics, report func() metrics.Report) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		hygiene(w.Header(), plainText)
		_, _ = io.WriteString(w, "ok")
	})
	mux.Handle("/metrics", m.Handler())
	mux.HandleFunc("/stats.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", jsonType)
		hygiene(w.Header(), jsonType)
		_ = json.NewEncoder(w).Encode(report())
	})
	return mux
}
