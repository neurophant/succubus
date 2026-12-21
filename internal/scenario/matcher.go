// SPDX-License-Identifier: MIT

package scenario

import (
	"net/http"
	"net/url"
	"strings"
)

// Request is the normalized shape of one incoming request, built once for it.
type Request struct {
	Method   string
	Path     string // the decoded path of the request
	RawQuery string
	Values   url.Values
	Header   http.Header
	Body     []byte // read lazily by the server, never past its body limit
}

// Surface is the attack surface a when in its string form is matched against: the path
// with the query as the client wrote it, the path with the query decoded — a client
// encodes what it sends, and the characters a when looks for show in the decoded line —
// and the body.
func (r *Request) Surface() string {
	decoded := make([]string, 0, len(r.RawQuery))
	for _, pair := range queryPairs(r.RawQuery) {
		decoded = append(decoded, pair[0]+"="+pair[1])
	}
	return r.Path + "?" + r.RawQuery + "\n" + r.Path + "?" + strings.Join(decoded, "&") + "\n" + string(r.Body)
}

// Match reports whether every field the matcher carries holds for the request.
func (m *Matcher) Match(r *Request) bool {
	if m.Method != "" && !strings.EqualFold(r.Method, m.Method) {
		return false
	}
	if m.Path != "" && r.Path != m.Path {
		return false
	}
	if m.PathPrefix != "" && !strings.HasPrefix(r.Path, m.PathPrefix) {
		return false
	}
	if m.pathRe != nil && !m.pathRe.MatchString(r.Path) {
		return false
	}
	if m.queryRe != nil && !m.queryRe.MatchString(r.RawQuery) {
		return false
	}
	if m.Header != "" {
		value := r.Header.Get(m.Header)
		if m.headerRe == nil && value == "" {
			return false
		}
		if m.headerRe != nil && !m.headerRe.MatchString(value) {
			return false
		}
	}
	return m.bodyRe == nil || m.bodyRe.Match(r.Body)
}

// Match reports whether the when holds for the request.
func (g *Guard) Match(r *Request) bool {
	if g.M != nil {
		return g.M.Match(r)
	}
	return g.surfaceRe != nil && g.surfaceRe.MatchString(r.Surface())
}

// ReadsBody reports whether the when is matched against the body of a request.
func (g *Guard) ReadsBody() bool {
	return g.surfaceRe != nil || (g.M != nil && g.M.bodyRe != nil)
}
