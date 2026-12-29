// SPDX-License-Identifier: MIT

package generator

import (
	"bytes"
	"crypto/md5" //nolint:gosec // the width of the digest only sets the width of a tag; nothing is verified by it
	"encoding/csv"
	"math"
	"strconv"
	"time"
)

// listingHead names the columns of a listing of stored objects.
const listingHead = "key,size_bytes,last_modified,etag,storage class,note\n"

// The layouts of the date in the name of an object and of its moment in the listing.
const (
	listingDay   = "2006-01-02"
	listingMonth = "2006/01"
)

// The vocabulary of a listing: where an object lies, what it holds, how it is packed, how
// it is kept and what is noted of it.
var (
	listingPlaces = []string{"backups/mysql", "backups/postgres", "backups/mongo", "uploads", "dumps", "snapshots/db", "exports/ledger", "wal/archive"}
	listingNames  = []string{"full", "incremental", "weekly", "nightly", "orders", "users", "billing", "audit", "base", "chunk"}
	listingPacks  = []string{"sql.gz", "dump", "tar.zst", "zip", "bak", "sql"}
	listingKeep   = []string{"STANDARD", "STANDARD", "STANDARD_IA", "GLACIER", "DEEP_ARCHIVE"}
	listingNotes  = []string{"", "", "", "", "encrypted", "verified", "checksum ok", "restored from snapshot", "partial"}
)

// An object of a listing is from a megabyte to seven gigabytes, and its size is spread
// evenly over the magnitudes between: the sizes of files were reported long-tailed — many
// small and few great (Downey, Lognormal and Pareto Distributions in the Internet, Computer
// Communications) — and a draw even over the magnitudes keeps that shape with no parameter of
// its own.
//
// The tag of an object is the digest of its content, thirty-two hexadecimal digits; for an
// object put in parts it is that digest and the count of the parts after a dash. What the
// store of objects states of parts is read in its guide (Amazon S3 User Guide, Amazon S3
// multipart upload limits): an object is put in parts from a hundred megabytes, a part is
// from five mebibytes, and an upload holds at most ten thousand parts. A part here is the
// least power of two not under five mebibytes.
const (
	listingLeast       = uint64(1 << 20)
	listingMost        = uint64(7 << 30)
	multipartFrom      = uint64(100 << 20)
	partBytes          = uint64(8 << 20)
	tagHex             = md5.Size * 2
	partsAnUploadTakes = 10_000
)

// largestMultipart is the count of parts of the greatest object of the listing.
const largestMultipart = (listingMost + partBytes - 1) / partBytes

func openListing(d *draft) {
	d.buf = append(d.buf, listingHead...)
}

// listingSize returns the size of an object in bytes, spread evenly over the magnitudes
// between the least and the most.
func (d *draft) listingSize() uint64 {
	magnitude := math.Log(float64(listingMost) / float64(listingLeast))
	return uint64(float64(listingLeast) * math.Exp(d.rng.Float64()*magnitude))
}

// listingTag returns the tag of an object of a size: its digest, and the count of its parts
// after a dash when it was put in parts.
func (d *draft) listingTag(size uint64) string {
	tag := d.hexText(tagHex)
	if size < multipartFrom {
		return tag
	}
	return tag + "-" + strconv.FormatUint((size+partBytes-1)/partBytes, 10)
}

// listingRow appends one object of the listing: where it lies, dated, how big, when it
// was changed, with its tag, its class and a note.
func (d *draft) listingRow() {
	at := d.past(pastYears)
	size := d.listingSize()
	d.csvRow([]string{
		d.pick(listingPlaces) + "/" + at.Format(listingMonth) + "/" + d.pick(listingNames) + "-" + at.Format(listingDay) + "." + d.pick(listingPacks),
		strconv.FormatUint(size, 10),
		at.Format(time.RFC3339),
		d.listingTag(size),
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
