// SPDX-License-Identifier: MIT

package cve

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
)

// fileRe names the files of records: the identifier of the record, in JSON.
var fileRe = regexp.MustCompile(`^(CVE-[0-9]{4}-[0-9]{4,19})\.json$`)

const (
	// The parts of an identifier: the word CVE, four digits of the year, and the number.
	cveWord    = len("CVE-")
	yearDigits = 4

	// leafDigits is how many digits of the number the leaf of a year leaves out, with xxx in
	// their place: the repository of the CVE Program keeps CVE-2021-44228 in 44xxx,
	// CVE-1999-0001 in 0xxx and CVE-2026-152070 in 152xxx.
	leafDigits = 3
)

// Unread is a file of a record that could not be read, and what kept it from reading.
type Unread struct {
	Place  string // where the file stands, from the root of the copy
	Reason string
}

// String names the file and its reason.
func (u Unread) String() string { return u.Place + ": " + u.Reason }

// Load reads every record of a copy of the CVE List — a directory tree with a file a record,
// as the repository of the CVE Program and its archives carry it — and returns the records
// that stand published and the files of the records that could not be read. A file of another
// name is left alone, and so is a record its authority rejected; a file that does not hold
// the record its name fixes, or holds a record that does not read, stands among the unread —
// one record does not close the rest of the copy. A tree in which no record stands is refused.
func Load(data fs.FS) ([]Record, []Unread, error) {
	var records []Record
	var unread []Unread
	err := fs.WalkDir(data, ".", func(place string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		id := fileRe.FindStringSubmatch(entry.Name())
		if id == nil {
			return nil
		}
		record, err := read(data, place, id[1])
		if errors.Is(err, ErrRejected) {
			return nil
		}
		if err != nil {
			unread = append(unread, Unread{place, err.Error()})
			return nil
		}
		records = append(records, record)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	if len(records) == 0 {
		if len(unread) > 0 {
			return nil, nil, fmt.Errorf("no published record stands under the directory; the first that could not be read: %s", unread[0])
		}
		return nil, nil, errors.New("no published record stands under the directory: a file of a record is named CVE-<year>-<number>.json")
	}
	return records, unread, nil
}

// Find returns the record of an identifier in a copy of the CVE List. It reads the file where
// the repository of the CVE Program keeps the record — under the year of the identifier, in
// the leaf that names the number without its last three digits — whether the directory named
// is the root of the copy or its directory of the records; and when no file stands there, it
// looks for the record through the tree.
func Find(data fs.FS, id string) (Record, error) {
	if !ValidID(id) {
		return Record{}, fmt.Errorf("%q is no identifier of a record: CVE-, four digits of the year and the number", id)
	}
	year, number := id[cveWord:cveWord+yearDigits], id[cveWord+yearDigits:]
	name := path.Join(year, number[:len(number)-leafDigits]+"xxx", id+".json")
	for _, dir := range []string{"cves", "."} {
		place := path.Join(dir, name)
		if _, err := fs.Stat(data, place); err == nil {
			return read(data, place, id)
		}
	}
	record, err := search(data, id)
	if err != nil {
		return Record{}, err
	}
	return record, nil
}

// search walks the tree for the file of a record that stands nowhere the repository keeps it.
func search(data fs.FS, id string) (Record, error) {
	var found *Record
	err := fs.WalkDir(data, ".", func(place string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || entry.Name() != id+".json" {
			return nil
		}
		record, err := read(data, place, id)
		if err != nil {
			return err
		}
		found = &record
		return fs.SkipAll
	})
	if err != nil && !errors.Is(err, fs.SkipAll) {
		return Record{}, err
	}
	if found == nil {
		return Record{}, fmt.Errorf("no record %s stands under the directory", id)
	}
	return *found, nil
}

// read reads the record of a file and holds its identifier against the name of the file. What
// it refuses it names by the record, never by the file: the caller stands where the file is.
func read(data fs.FS, place, id string) (Record, error) {
	raw, err := fs.ReadFile(data, place)
	if err != nil {
		return Record{}, err
	}
	record, err := Parse(raw)
	if err != nil {
		return Record{}, err
	}
	if record.ID != id {
		return Record{}, fmt.Errorf("the file is named for %s and holds the record %s", id, record.ID)
	}
	return record, nil
}
