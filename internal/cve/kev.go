// SPDX-License-Identifier: MIT

package cve

import (
	"encoding/json"
	"fmt"
)

// Catalog names the records of the CVE List that the catalog of known exploited
// vulnerabilities of CISA holds — those known to be exploited.
type Catalog map[string]bool

// catalog is the file of the catalog as its schema fixes it: a count of the vulnerabilities
// and the vulnerabilities themselves, each with the identifier of its record.
type catalog struct {
	Count           int `json:"count"`
	Vulnerabilities []struct {
		ID string `json:"cveID"`
	} `json:"vulnerabilities"`
}

// Has reports whether the catalog names a record. A catalog that was not read names none.
func (c Catalog) Has(id string) bool { return c[id] }

// ParseCatalog reads the file of the catalog of known exploited vulnerabilities. A file whose
// count differs from the vulnerabilities it carries is refused: it is cut or mixed.
func ParseCatalog(data []byte) (Catalog, error) {
	var c catalog
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("not the catalog of known exploited vulnerabilities: %w", err)
	}
	if c.Count != len(c.Vulnerabilities) {
		return nil, fmt.Errorf("not the catalog of known exploited vulnerabilities: it counts %d vulnerabilities and carries %d",
			c.Count, len(c.Vulnerabilities))
	}
	out := Catalog{}
	for _, vulnerability := range c.Vulnerabilities {
		if !ValidID(vulnerability.ID) {
			return nil, fmt.Errorf("the catalog names %q, which is no identifier of a record", vulnerability.ID)
		}
		out[vulnerability.ID] = true
	}
	return out, nil
}
