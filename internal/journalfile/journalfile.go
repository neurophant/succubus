// SPDX-License-Identifier: MIT

// Package journalfile keeps the journal of requests in a file: one line of JSON a request,
// appended in the order the answers ended, and nothing else written.
package journalfile

import (
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"sync"

	"github.com/neurophant/succubus/internal/journal"
)

// File is the journal of requests in one file, open for appending.
type File struct {
	mu     sync.Mutex
	out    io.Writer // where the lines go
	file   *os.File  // the file behind the writer; nil when the lines go elsewhere
	log    *slog.Logger
	failed bool // a write failed and none succeeded since
}

// Open opens the file of the journal for appending and makes it when it is not there. The
// file keeps what clients sent — addresses, agents, paths, queries — so it is the
// operator's alone: nobody else reads it or writes to it.
func Open(path string, log *slog.Logger) (*File, error) {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600) //nolint:gosec // the path is the operator's own, given in the configuration
	if err != nil {
		return nil, err
	}
	return &File{out: file, file: file, log: log}, nil
}

// Record writes the entry of a request as one line. A write that fails is said once and
// said no more until a write succeeds: a broken disk is one fact, and a line a request
// would bury every other.
func (f *File) Record(entry journal.Entry) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := json.NewEncoder(f.out).Encode(entry); err != nil {
		if !f.failed {
			f.failed = true
			f.log.Error("the journal of the requests takes nothing", "err", err)
		}
		return
	}
	f.failed = false
}

// Close closes the file of the journal.
func (f *File) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.file == nil {
		return nil
	}
	return f.file.Close()
}
