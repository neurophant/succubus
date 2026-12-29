// SPDX-License-Identifier: MIT

package generator

import (
	"encoding/binary"
	"hash/fnv"
	"strings"
	"time"
)

// siteNames draws the names of a labyrinth: the values a template asks for under "site.".
// A name draws from a source made of the seed of the labyrinth and of the name itself, so it
// keeps one value in every answer of the labyrinth, whatever an answer draws before it; a
// numeric suffix gives a name a value of its own, as it does under "fake.". A name draws its
// value once in an answer and keeps it there, whatever asks for it again.
type siteNames struct {
	seed    uint64
	now     time.Time
	domains []string
	sources map[string]Fake
	values  map[string]string
}

// newSiteNames returns the names of a labyrinth on the seed of the labyrinth, dated by the
// moment of the answer and with its hosts under the domains given.
func newSiteNames(seed uint64, now time.Time, domains []string) siteNames {
	return siteNames{seed: seed, now: now, domains: domains, sources: map[string]Fake{}, values: map[string]string{}}
}

// Value returns the value of a name of a labyrinth — as the template carries it, "site." and
// a suffix included — and false when its kind is not one the generator draws. An address of
// the labyrinth is a login of the name at the domain of the labyrinth.
func (s *siteNames) Value(name string) (string, bool) {
	if value, drawn := s.values[name]; drawn {
		return value, true
	}
	kind, _ := strings.CutPrefix(independent.ReplaceAllString(name, ""), "site.")
	if _, known := fakeKinds[kind]; !known && kind != addressKind {
		return "", false
	}
	var value string
	if kind == addressKind {
		domain, _ := s.Value("site.domain")
		value = s.source(name).Username() + "@" + domain
	} else {
		value, _ = s.source(name).Value(kind)
	}
	s.values[name] = value
	return value, true
}

// source returns the values a name draws from, made at its first use from the seed of the
// labyrinth and the name.
func (s *siteNames) source(name string) Fake {
	source, known := s.sources[name]
	if !known {
		source = NewFake(nameSeed(s.seed, name), s.now, s.domains)
		s.sources[name] = source
	}
	return source
}

// nameSeed derives the seed of one name from the seed of the labyrinth and the name: the
// FNV-1a hash of the standard library over the two.
func nameSeed(seed uint64, name string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write(binary.BigEndian.AppendUint64(nil, seed)) // the write of a hash never fails
	_, _ = h.Write([]byte(name))
	return h.Sum64()
}
