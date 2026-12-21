// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"log/slog"

	"github.com/neurophant/succubus/internal/journal"
	"github.com/neurophant/succubus/internal/journalfile"
)

// openJournal opens the journal of the requests where the configuration names one. It is
// the one file a run writes, and it opens before anything listens, so a file that cannot be
// opened costs the start and names the file. An empty path keeps no journal: the run
// returns no journal, and no line is built. The file closes by the function returned, once
// the answers in flight have ended.
func openJournal(path string, log *slog.Logger) (journal.Journal, func(), error) {
	if path == "" {
		return nil, func() {}, nil
	}
	file, err := journalfile.Open(path, log)
	if err != nil {
		return nil, nil, fmt.Errorf("the journal of the requests, %s: %w", path, err)
	}
	log.Info("the journal of the requests is kept", "file", path)
	return file, func() {
		if err := file.Close(); err != nil {
			log.Error("close the journal of the requests", "err", err)
		}
	}, nil
}
