// SPDX-License-Identifier: MIT

package generator

import (
	"crypto/md5"  //nolint:gosec // the digest only formats a fake value; nothing is verified by it
	"crypto/sha1" //nolint:gosec // the digest only formats a fake value; nothing is verified by it
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"maps"
	"net"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// moment is the moment of the response the fake values are dated by in the tests.
var moment = time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)

// seedCount is the number of seeds the safety of the fake values is read over in the
// tests. Measured on them: every network RFC 1918 reserves for private use and every
// safe top-level domain is drawn.
const seedCount = 50

func fakeOf(seed uint64) Fake {
	return NewFake(seed, moment)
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

func assertSafeHost(t *testing.T, host string) {
	t.Helper()
	require.Contains(t, safeTLD, tldOf(host), "host %q is not under a safe domain", host)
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

		assertSafeHost(t, fake.Domain())
		suffixes[tldOf(fake.Domain())] = true

		user, host, found := strings.Cut(fake.Email(), "@")
		require.True(t, found)
		assert.NotEmpty(t, user)
		assertSafeHost(t, host)

		password := fake.Password()
		require.True(t, strings.HasPrefix(password, fakeMarker), "seed %d: %q", seed, password)
		assert.NotEmpty(t, strings.TrimPrefix(password, fakeMarker))

		parts := strings.Split(fake.JWT(), ".")
		require.Len(t, parts, 3)
		claims, err := base64.RawURLEncoding.DecodeString(parts[1])
		require.NoError(t, err)
		assert.Contains(t, string(claims), `"iss":"`+FakeIssuer+`"`, "seed %d", seed)
	}
	// The first octets of the three networks RFC 1918 reserves for private use.
	assert.Equal(t, map[string]bool{"10": true, "172": true, "192": true}, networks)
	assert.Len(t, suffixes, len(safeTLD))
}

func TestFake_Determinism(t *testing.T) {
	const seed = 7
	assert.Equal(t, valuesOf(t, seed), valuesOf(t, seed))
	assert.NotEqual(t, valuesOf(t, seed), valuesOf(t, seed+1))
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
