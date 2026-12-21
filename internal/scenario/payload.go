// SPDX-License-Identifier: MIT

package scenario

import (
	"net/url"
	"regexp"
	"strings"
)

// BaitMaxBytes is the most a bait of a state may be once rendered: the rule of the format
// on baits, which the renderer enforces when it renders one.
const BaitMaxBytes = 320

// Payload returns what the attacker sent, as the templates take it; the renderer makes it
// safe. The value of the first parameter of the query in which the regex of the rule that
// matched finds a match, when the rule has one; else the value of the first parameter when
// the query holds one; else the last segment of the path.
func Payload(matched *Guard, r *Request) string {
	values := make([]string, 0)
	for _, pair := range queryPairs(r.RawQuery) {
		values = append(values, pair[1])
	}
	if matched != nil {
		var re *regexp.Regexp
		switch {
		case matched.M != nil && matched.M.queryRe != nil:
			re = matched.M.queryRe
		case matched.surfaceRe != nil:
			re = matched.surfaceRe
		}
		if re != nil {
			for _, value := range values {
				if re.MatchString(value) {
					return value
				}
			}
		}
	}
	if len(values) > 0 {
		return values[0]
	}
	return r.Path[strings.LastIndex(r.Path, "/")+1:]
}

// queryPairs lists the parameters of a query in their order, each as its name and its
// value decoded; a part that does not decode stands as it is.
func queryPairs(rawQuery string) [][2]string {
	if rawQuery == "" {
		return nil
	}
	var pairs [][2]string
	for _, pair := range strings.Split(rawQuery, "&") {
		if pair == "" {
			continue
		}
		name, value, _ := strings.Cut(pair, "=")
		pairs = append(pairs, [2]string{decoded(name), decoded(value)})
	}
	return pairs
}

// decoded reads a part of a query as the client meant it; what does not decode stands as
// it came.
func decoded(part string) string {
	if unescaped, err := url.QueryUnescape(part); err == nil {
		return unescaped
	}
	return part
}
