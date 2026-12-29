// SPDX-License-Identifier: MIT

package server

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/neurophant/succubus/internal/metrics"
)

// jsonType is the content type of every JSON answer of the listener.
const jsonType = "application/json; charset=utf-8"

// reloadDone is the answer of a reload that went through: how many scenarios the run answers
// from now.
type reloadDone struct {
	Reloaded  bool `json:"reloaded"`
	Scenarios int  `json:"scenarios"`
}

// reloadFailed is the answer of a reload that did not go through: what stood in its way.
type reloadFailed struct {
	Error string `json:"error"`
}

// newManagement returns the handler of the listener that reports about the run: the health
// of the run, its metrics for Prometheus, its statistics in JSON and the reload of its
// standing set — and nothing else: every other path is not found. The reload is the one of
// the run; its error leaves the standing set in place and is the answer.
func newManagement(m *metrics.Metrics, report func() metrics.Report, reload func() (int, error)) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "ok")
	})
	mux.Handle("/metrics", m.Handler())
	mux.HandleFunc("/stats.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", jsonType)
		_ = json.NewEncoder(w).Encode(report())
	})
	// The method is part of the pattern: another method on the path is refused by the mux
	// itself, with the methods it takes.
	mux.HandleFunc("POST /reload", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", jsonType)
		scenarios, err := reload()
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(reloadFailed{Error: err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(reloadDone{Reloaded: true, Scenarios: scenarios})
	})
	return mux
}
