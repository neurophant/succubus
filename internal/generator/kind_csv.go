// SPDX-License-Identifier: MIT

package generator

import (
	"bytes"
	"encoding/csv"
	"time"
)

// listingHead names the columns of a listing of stored objects.
const listingHead = "key,size_bytes,last_modified,etag,storage_class,note\n"

// The layouts of the date in the name of an object and of its moment in the listing.
const (
	listingDay   = "2006-01-02"
	listingMonth = "2006/01"
)

// The vocabulary of a listing: where an object lies, what it holds, how it is packed, how
// it is kept, how big it is and what is noted of it.
var (
	listingPlaces = []string{"backups/mysql", "backups/postgres", "backups/mongo", "uploads", "dumps", "snapshots/db", "exports/ledger", "wal/archive"}
	listingNames  = []string{"full", "incremental", "weekly", "nightly", "orders", "users", "billing", "audit", "base", "chunk"}
	listingPacks  = []string{"sql.gz", "dump", "tar.zst", "zip", "bak", "sql"}
	listingKeep   = []string{"STANDARD", "STANDARD", "STANDARD_IA", "GLACIER", "DEEP_ARCHIVE"}
	listingSizes  = []string{"1048576", "5242880", "24117248", "73400320", "157286400", "268435456", "536870912", "1073741824", "2147483648", "7516192768"}
	listingNotes  = []string{"", "", "", "", "encrypted", "verified", "checksum ok", "restored from snapshot", "partial"}
)

func openListing(d *draft) {
	d.buf = append(d.buf, listingHead...)
}

// listingRow appends one object of the listing: where it lies, dated, how big, when it
// was changed, with its tag, its class and a note.
func (d *draft) listingRow() {
	at := d.past(pastYears)
	d.csvRow([]string{
		d.pick(listingPlaces) + "/" + at.Format(listingMonth) + "/" + d.pick(listingNames) + "-" + at.Format(listingDay) + "." + d.pick(listingPacks),
		d.pick(listingSizes),
		at.Format(time.RFC3339),
		d.hexText(hashHex),
		d.pick(listingKeep),
		d.pick(listingNotes),
	})
}

// baitListing makes the object of one record carry the bait in its note.
func baitListing(d *draft, record []byte) {
	row, err := csv.NewReader(bytes.NewReader(record)).Read()
	if err != nil {
		d.buf = append(d.buf, record...)
		return
	}
	row[len(row)-1] = d.bait
	d.csvRow(row)
}
