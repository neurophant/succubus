// SPDX-License-Identifier: MIT

// Package cve reads a local copy of the CVE List and of the catalog of known exploited
// vulnerabilities, keeps the records an operator asks for and names the skeletons that imitate
// the weakness of a record. It opens no connection: the data stands in the files the operator
// names.
package cve

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// The shapes the schema of the record format of the CVE List fixes, as its file
// schema/CVE_Record_Format.json in the repository CVEProject/cve-schema states them: a record
// is of the type CVE_RECORD; its identifier carries four digits of the year and from four to
// nineteen of the number; a weakness is an identifier of the dictionary, with no zero at the
// head; a description in English names its language en, en-US, en_UK and so on.
var (
	idRe       = regexp.MustCompile(`^CVE-[0-9]{4}-[0-9]{4,19}$`)
	weaknessRe = regexp.MustCompile(`^CWE-[1-9][0-9]*$`)
	englishRe  = regexp.MustCompile(`^en([_-][A-Za-z]{4})?([_-]([A-Za-z]{2}|[0-9]{3}))?$`)
)

// ErrRejected names a record that was rejected: the authority that assigned the identifier
// withdrew it, and no vulnerability stands behind it.
var ErrRejected = errors.New("the record is rejected by the authority that assigned it")

// Record is what a selection and an instruction stand on, of one record of the CVE List.
type Record struct {
	ID          string
	Published   time.Time // zero when the record names no date of publication
	Assigner    string    // the short name of the authority that assigned the identifier
	Description string    // in English, as the assigning authority wrote it
	Products    []string  // distinct, in the order of the record: the product, else the name of the package
	Vendors     []string  // distinct, in the order of the record
	Weaknesses  []string  // identifiers of the dictionary, distinct, in the order of the record — its own first, then those of the other publishers
	References  []string  // the links of the record, in their order
}

// record is the part of a record of the CVE List that a selection reads; the rest of the
// record stands unread.
type record struct {
	DataType string `json:"dataType"`
	Metadata struct {
		ID            string `json:"cveId"`
		State         string `json:"state"`
		Assigner      string `json:"assignerShortName"`
		DatePublished string `json:"datePublished"`
	} `json:"cveMetadata"`
	Containers struct {
		CNA container   `json:"cna"`
		ADP []container `json:"adp"`
	} `json:"containers"`
}

// container is what one publisher wrote of a record: the authority that assigned the
// identifier, or a publisher authorized to add to it.
type container struct {
	Descriptions []struct {
		Lang  string `json:"lang"`
		Value string `json:"value"`
	} `json:"descriptions"`
	Affected []struct {
		Vendor      string `json:"vendor"`
		Product     string `json:"product"`
		PackageName string `json:"packageName"`
	} `json:"affected"`
	ProblemTypes []struct {
		Descriptions []struct {
			CWE string `json:"cweId"`
		} `json:"descriptions"`
	} `json:"problemTypes"`
	References []struct {
		URL string `json:"url"`
	} `json:"references"`
}

// ValidID reports whether an identifier is one a record of the CVE List carries.
func ValidID(id string) bool { return idRe.MatchString(id) }

// ValidWeakness reports whether a name is an identifier of the dictionary of weaknesses.
func ValidWeakness(id string) bool { return weaknessRe.MatchString(id) }

// Parse reads one record of the CVE List. A record that is not of the record format is
// refused, and so is one whose dates do not read; a rejected record is refused with
// ErrRejected.
func Parse(data []byte) (Record, error) {
	var r record
	if err := json.NewDecoder(bytes.NewReader(data)).Decode(&r); err != nil {
		return Record{}, fmt.Errorf("not a record of the CVE List: %w", err)
	}
	if r.DataType != "CVE_RECORD" {
		return Record{}, fmt.Errorf("not a record of the CVE List: its dataType is %q", r.DataType)
	}
	if !ValidID(r.Metadata.ID) {
		return Record{}, fmt.Errorf("not a record of the CVE List: its cveId is %q", r.Metadata.ID)
	}
	switch r.Metadata.State {
	case "PUBLISHED":
	case "REJECTED":
		return Record{}, fmt.Errorf("%s: %w", r.Metadata.ID, ErrRejected)
	default:
		return Record{}, fmt.Errorf("%s: its state is %q, where the record format knows PUBLISHED and REJECTED", r.Metadata.ID, r.Metadata.State)
	}

	out := Record{ID: r.Metadata.ID, Assigner: r.Metadata.Assigner}
	var err error
	if out.Published, err = moment(r.Metadata.DatePublished); err != nil {
		return Record{}, fmt.Errorf("%s: %w", out.ID, err)
	}
	published := r.Containers.CNA
	for _, text := range published.Descriptions {
		if englishRe.MatchString(text.Lang) {
			out.Description = lines(text.Value)
			break
		}
	}
	for _, affected := range published.Affected {
		if name := affected.Product; name != "" {
			out.Products = appendDistinct(out.Products, name)
		} else if name := affected.PackageName; name != "" {
			out.Products = appendDistinct(out.Products, name)
		}
		if affected.Vendor != "" {
			out.Vendors = appendDistinct(out.Vendors, affected.Vendor)
		}
	}
	publishers := append([]container{published}, r.Containers.ADP...)
	for _, publisher := range publishers {
		for _, problem := range publisher.ProblemTypes {
			for _, text := range problem.Descriptions {
				if ValidWeakness(text.CWE) {
					out.Weaknesses = appendDistinct(out.Weaknesses, text.CWE)
				}
			}
		}
	}
	for _, reference := range published.References {
		if reference.URL != "" {
			out.References = appendDistinct(out.References, reference.URL)
		}
	}
	return out, nil
}

// moment reads a timestamp of the record format: RFC 3339. An absent timestamp is the zero
// moment.
func moment(text string) (time.Time, error) {
	if text == "" {
		return time.Time{}, nil
	}
	at, err := time.Parse(time.RFC3339, text)
	if err != nil {
		return time.Time{}, fmt.Errorf("the date %q is no timestamp of RFC 3339: %w", text, err)
	}
	return at.UTC(), nil
}

// lines brings the line breaks of a text to one form: the records carry both.
func lines(text string) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
}

// appendDistinct appends a name that stands nowhere in the list yet.
func appendDistinct(list []string, name string) []string {
	for _, standing := range list {
		if standing == name {
			return list
		}
	}
	return append(list, name)
}
