// SPDX-License-Identifier: MIT

package scenario

import "regexp"

// Placeholders names every placeholder a template may carry, without its numeric suffix: the
// suffix selects a value independent of the others. Under "fake." every answer draws its
// values anew; under "site." the values are the names of the labyrinth, the same in every
// answer of it.
var Placeholders = map[string]bool{
	"payload": true, "request_id": true, "host": true, "origin": true, "remote_addr": true,
	"now_rfc3339": true, "now_unix": true, "visit": true, "visit_next": true,
	"fake.ipv4": true, "fake.uuid": true, "fake.email": true, "fake.username": true,
	"fake.name": true, "fake.domain": true, "fake.password": true,
	"fake.md5": true, "fake.sha1": true, "fake.sha256": true, "fake.b64": true,
	"fake.jwt": true, "fake.iso8601": true,
	"site.ipv4": true, "site.uuid": true, "site.email": true, "site.username": true,
	"site.name": true, "site.domain": true, "site.password": true,
	"site.md5": true, "site.sha1": true, "site.sha256": true, "site.b64": true,
	"site.jwt": true, "site.iso8601": true,
}

var (
	placeholderRe = regexp.MustCompile(`\{\{([^{}]*)\}\}`)
	suffixRe      = regexp.MustCompile(`\.\d+$`)
)

// UnknownPlaceholders lists, in order, the placeholders of a template the format does not name.
func UnknownPlaceholders(template string) []string {
	var unknown []string
	for _, match := range placeholderRe.FindAllStringSubmatch(template, -1) {
		if name := suffixRe.ReplaceAllString(match[1], ""); !Placeholders[name] {
			unknown = append(unknown, match[1])
		}
	}
	return unknown
}
