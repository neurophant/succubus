// SPDX-License-Identifier: MIT

package generator

import (
	"crypto/md5"  //nolint:gosec // the digest only formats a fake value; nothing is verified by it
	"crypto/sha1" //nolint:gosec // the digest only formats a fake value; nothing is verified by it
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"maps"
	"net"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// moment is the moment of the response the fake values are dated by in the tests.
var moment = time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)

// seedCount is the number of seeds the safety of the fake values is read over in the
// tests. Measured on them: every network RFC 1918 reserves for private use and every
// safe top-level domain is drawn.
const seedCount = 50

// fakeOf returns the fake values of a seed; the domains given are the ones the operator
// set, and none stands for the zones that are not delegated.
func fakeOf(seed uint64, domains ...string) Fake {
	return NewFake(seed, moment, domains)
}

// valuesOf draws every fake value of a seed in the order of the kinds, so that two calls
// draw the same sequence.
func valuesOf(t *testing.T, seed uint64) map[string]string {
	t.Helper()
	fake := fakeOf(seed)
	values := map[string]string{}
	for _, kind := range slices.Sorted(maps.Keys(fakeKinds)) {
		value, known := fake.Value(kind)
		require.True(t, known, kind)
		values[kind] = value
	}
	return values
}

// tldOf returns the last label of a host: the domain it stands under.
func tldOf(host string) string {
	return host[strings.LastIndex(host, ".")+1:]
}

// domainOf returns the domain a host stands under among the domains given, and the empty
// string when it stands under none of them.
func domainOf(host string, domains []string) string {
	for _, domain := range domains {
		if strings.HasSuffix(host, "."+domain) {
			return domain
		}
	}
	return ""
}

// assertHostUnder says a host stands under one of the domains given — under the zones that
// are not delegated when none is given.
func assertHostUnder(t *testing.T, host string, domains ...string) {
	t.Helper()
	if len(domains) == 0 {
		domains = fallbackZones
	}
	require.NotEmpty(t, domainOf(host, domains), "host %q stands under none of %q", host, domains)
}

// assertNoMarker says a text carries none of the markers that gave the invented values
// away: who read one saw at once that the value was made up, and the trap with it.
func assertNoMarker(t *testing.T, text string) {
	t.Helper()
	lower := strings.ToLower(text)
	for _, marker := range []string{"fake-", "akiafake", "succubus", "sk-live-fake"} {
		assert.NotContains(t, lower, marker)
	}
}

func TestFakeSafety(t *testing.T) {
	networks := map[string]bool{}
	suffixes := map[string]bool{}
	for seed := uint64(1); seed <= seedCount; seed++ {
		fake := fakeOf(seed)

		ip := net.ParseIP(fake.IPv4()).To4()
		require.NotNil(t, ip, "seed %d", seed)
		assert.True(t, ip.IsPrivate(), "seed %d: %s is a public address", seed, ip)
		networks[strconv.Itoa(int(ip[0]))] = true

		domain := fake.Domain()
		assertHostUnder(t, domain)
		suffixes[tldOf(domain)] = true

		password := fake.Password()
		assert.Regexp(t, "^[a-z]+$", password, "seed %d: a password is letters, nothing that breaks a quoting", seed)

		parts := strings.Split(fake.JWT(), ".")
		require.Len(t, parts, 3)
		claims, err := base64.RawURLEncoding.DecodeString(parts[1])
		require.NoError(t, err)
		var payload struct {
			Issuer string `json:"iss"`
		}
		require.NoError(t, json.Unmarshal(claims, &payload))
		assertHostUnder(t, payload.Issuer)
	}
	// The first octets of the three networks RFC 1918 reserves for private use.
	assert.Equal(t, map[string]bool{"10": true, "172": true, "192": true}, networks)
	assert.Len(t, suffixes, len(fallbackZones), "every zone that is not delegated is drawn")
}

// TestFake_Domains is the domains of the invented hosts: set by the operator, the host of a
// value, the host of an address and the issuer of a token stand under one of them, and each
// of them is drawn; the same seed gives the same host, and a domain of the operator moves
// the host off the zones that are not delegated.
func TestFake_Domains(t *testing.T) {
	given := []string{"corp.example.com", "internal.example.net"}
	drawn := map[string]bool{}
	for seed := uint64(1); seed <= seedCount; seed++ {
		fake := fakeOf(seed, given...)

		domain := fake.Domain()
		drawn[domainOf(domain, given)] = true
		assertHostUnder(t, domain, given...)

		parts := strings.Split(fake.JWT(), ".")
		claims, err := base64.RawURLEncoding.DecodeString(parts[1])
		require.NoError(t, err)
		var payload struct {
			Issuer string `json:"iss"`
		}
		require.NoError(t, json.Unmarshal(claims, &payload))
		assertHostUnder(t, payload.Issuer, given...)
	}
	assert.Equal(t, map[string]bool{"corp.example.com": true, "internal.example.net": true}, drawn, "every domain given is drawn")

	const seed = 7
	assert.Equal(t, fakeOf(seed, given...).Domain(), fakeOf(seed, given...).Domain())
	assert.NotEqual(t, fakeOf(seed, given...).Domain(), fakeOf(seed).Domain(), "the domains of the operator stand for the zones that are not delegated")
}

func TestFake_Determinism(t *testing.T) {
	const seed = 7
	assert.Equal(t, valuesOf(t, seed), valuesOf(t, seed))
	assert.NotEqual(t, valuesOf(t, seed), valuesOf(t, seed+1))
}

// TestFake_Names reads that a name is a given name with a surname — each a word of its
// vocabulary, written with a capital letter —, that the login is the two in lowercase letters,
// set against each other in every way a login is written, and that the label of a host is an
// English word.
func TestFake_Names(t *testing.T) {
	forms := map[string]bool{}
	for seed := uint64(1); seed <= seedCount; seed++ {
		fake := fakeOf(seed)

		name, login := fake.Person()
		given, family, found := strings.Cut(name, " ")
		require.True(t, found, "seed %d: the name %q", seed, name)
		assert.Regexp(t, nameWord, given, "seed %d: the given name %q", seed, given)
		assert.Regexp(t, nameWord, family, "seed %d: the surname %q", seed, family)
		first, last := strings.ToLower(given), strings.ToLower(family)
		way := map[string]string{
			first + "." + last: "a dot", first + last: "one word", first + "_" + last: "an underscore", first[:1] + last: "the first letter",
		}[login]
		assert.NotEmpty(t, way, "seed %d: the login %q is written from the name %q", seed, login, name)
		forms[way] = true

		assert.Regexp(t, loginWord, fake.Username(), "seed %d: a login is lowercase letters", seed)
		assert.Regexp(t, personWord, fake.Name(), "seed %d: a name is a given name with a surname", seed)

		label, _, _ := strings.Cut(fake.Domain(), ".")
		assert.Regexp(t, englishWord, label, "seed %d: the label of the host %q", seed, label)
	}
	assert.Len(t, forms, len(loginForms), "every way of writing a login is drawn")
}

func TestFake_Digests(t *testing.T) {
	fake := fakeOf(1)
	for _, tc := range []struct {
		kind  string
		value string
		size  int
	}{
		{"md5", fake.MD5(), md5.Size},    //nolint:gosec // the digest only formats a fake value; nothing is verified by it
		{"sha1", fake.SHA1(), sha1.Size}, //nolint:gosec // the digest only formats a fake value; nothing is verified by it
		{"sha256", fake.SHA256(), sha256.Size},
	} {
		raw, err := hex.DecodeString(tc.value)
		require.NoError(t, err, tc.kind)
		assert.Len(t, raw, tc.size, tc.kind)
	}
}

// TestFake_UUID reads that an identifier is a version 4 UUID as the standard library makes
// one: it parses, and its version and its variant are those of a UUID of the standard.
func TestFake_UUID(t *testing.T) {
	standard := uuid.NewV4()
	for seed := uint64(1); seed <= seedCount; seed++ {
		id, err := uuid.Parse(fakeOf(seed).UUID())
		require.NoError(t, err, "seed %d", seed)
		assert.Equal(t, standard[6]>>4, id[6]>>4, "seed %d: the version", seed)
		assert.Equal(t, standard[8]&0xc0, id[8]&0xc0, "seed %d: the variant", seed)
	}
}

func TestFake_B64(t *testing.T) {
	value := fakeOf(1).B64()
	raw, err := base64.StdEncoding.DecodeString(value)
	require.NoError(t, err)
	assert.Len(t, raw, b64Bytes)
	assert.NotContains(t, value, "=")
}

func TestFake_JWT(t *testing.T) {
	token := strings.Split(fakeOf(1).JWT(), ".")
	require.Len(t, token, 3)
	for _, part := range token {
		assert.NotContains(t, part, "=")
	}
	header, err := base64.RawURLEncoding.DecodeString(token[0])
	require.NoError(t, err)
	assert.JSONEq(t, `{"alg":"HS256","typ":"JWT"}`, string(header))
	signature, err := base64.RawURLEncoding.DecodeString(token[2])
	require.NoError(t, err)
	assert.Len(t, signature, sha256.Size)

	other := strings.Split(fakeOf(2).JWT(), ".")
	assert.NotEqual(t, token[2], other[2], "the signature is random")
}

func TestFake_ISO8601(t *testing.T) {
	for seed := uint64(1); seed <= seedCount; seed++ {
		at, err := time.Parse(time.RFC3339, fakeOf(seed).ISO8601())
		require.NoError(t, err, "seed %d", seed)
		assert.False(t, at.Before(moment.Add(-pastWindow)), "seed %d: %s lies before the window", seed, at)
		assert.False(t, at.After(moment), "seed %d: %s lies in the future", seed, at)
	}
}

func TestFake_UnknownKind(t *testing.T) {
	_, known := fakeOf(1).Value("credit_card")
	assert.False(t, known)
}
