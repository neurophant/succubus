// SPDX-License-Identifier: MIT

package generator

import (
	"crypto/md5"  //nolint:gosec // the digest only formats a fake value; nothing is verified by it
	"crypto/sha1" //nolint:gosec // the digest only formats a fake value; nothing is verified by it
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"math/rand/v2"
	"net/netip"
	"strings"
	"time"
	"uuid"
)

// b64Bytes is the number of random bytes behind a fake base64 value, thirty-two
// characters once encoded: the owner's design decision.
const b64Bytes = 24

// pastWindow is how far back the fake moment of a response lies: the owner's design
// decision.
const pastWindow = 180 * 24 * time.Hour

// fallbackZones are the top-level domains a generated host ends with while the operator
// sets none of their own. Neither is delegated in the public root, as the database of the
// root zone of IANA shows, so no generated address reaches a real party.
var fallbackZones = []string{"internal", "corp"}

// Fake draws the invented values of one response. Nothing it draws is a value of the real
// world, and nothing leads to a third party on its own: an address is private, a host
// stands under a domain the operator set or, while none is set, under a top-level domain
// that is not delegated, and every secret is made from the seed. Nothing it draws marks
// itself as invented: a value that does gives the trap away.
type Fake struct {
	rng     *rand.Rand
	now     time.Time
	domains []string // the domains a generated host stands under: the operator's, or the fallback zones
}

// NewFake returns the fake values of one response, drawn from the generators of its seed
// and dated by its moment; a host stands under one of the domains given.
func NewFake(seed uint64, now time.Time, domains []string) Fake {
	if len(domains) == 0 {
		domains = fallbackZones
	}
	return Fake{rng: NewRNG(seed), now: now, domains: domains}
}

// privateNetworks are the networks RFC 1918 reserves for private use in IPv4; an address of
// a response is one of theirs.
var privateNetworks = []netip.Prefix{
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.168.0.0/16"),
}

// IPv4 returns an address of a private network only: one of the networks RFC 1918 reserves
// for private use, and an address of it, each as likely as any other.
func (f Fake) IPv4() string {
	network := privateNetworks[f.rng.IntN(len(privateNetworks))]
	first := network.Addr().As4()
	hosts := uint32(1) << (network.Addr().BitLen() - network.Bits())
	host := f.rng.Uint32N(hosts)
	var address [4]byte
	binary.BigEndian.PutUint32(address[:], binary.BigEndian.Uint32(first[:])+host)
	return netip.AddrFrom4(address).String()
}

// UUID returns an identifier in the shape of a version 4 UUID, as RFC 9562 states it: sixteen
// bytes of the response's generator, with the version in the high nibble of the seventh byte
// and the variant in the two high bits of the ninth.
func (f Fake) UUID() string {
	var id uuid.UUID
	copy(id[:], f.random(len(id)))
	id[6] = id[6]&0x0f | 0x40
	id[8] = id[8]&0x3f | 0x80
	return id.String()
}

// loginForms are the ways an application writes the login of a person from a given name and
// a surname, in lowercase letters.
var loginForms = []func(given, family string) string{
	func(given, family string) string { return given + "." + family },
	func(given, family string) string { return given + family },
	func(given, family string) string { return given + "_" + family },
	func(given, family string) string { return given[:1] + family },
}

// pick returns a word of a list, by the generator.
func (f Fake) pick(list []string) string {
	return list[f.rng.IntN(len(list))]
}

// wordOf returns a word of a vocabulary, drawn by the generator of the fake values.
func (f Fake) wordOf(v *vocabulary) string {
	return string(v.appendWord(nil, f.rng))
}

// appendWord appends a word of a vocabulary to b, drawn by the generator of the fake values.
func (f Fake) appendWord(b []byte, v *vocabulary) []byte {
	return v.appendWord(b, f.rng)
}

// capital returns a word with a capital letter at its start: a vocabulary draws small letters.
func capital(word string) string {
	return string(word[0]-'a'+'A') + word[1:]
}

// Person returns a person — a given name and a surname, each a word of its vocabulary — and
// the login an application gives them: the two in lowercase letters, set against each other in
// one of the ways applications write them.
func (f Fake) Person() (name, login string) {
	given, family := f.wordOf(givenNames), f.wordOf(familyNames)
	return capital(given) + " " + capital(family), loginForms[f.rng.IntN(len(loginForms))](given, family)
}

// Username returns the login of a person.
func (f Fake) Username() string {
	_, login := f.Person()
	return login
}

// Name returns the name of a person.
func (f Fake) Name() string {
	name, _ := f.Person()
	return name
}

// Domain returns a host under one of the domains of the response: an English word as the
// label, and the domain.
func (f Fake) Domain() string {
	return f.wordOf(englishWords) + "." + f.pick(f.domains)
}

// Password returns a password: two English words in a row. None of its characters breaks the
// quoting of a format the password is rendered into.
func (f Fake) Password() string {
	return string(f.appendWord(f.appendWord(nil, englishWords), englishWords))
}

// MD5 returns a digest in the shape of an MD5 hash, taken over a random identifier.
func (f Fake) MD5() string {
	digest := md5.Sum([]byte(f.identifier())) //nolint:gosec // the digest only formats a fake value; nothing is verified by it
	return hex.EncodeToString(digest[:])
}

// SHA1 returns a digest in the shape of a SHA-1 hash, taken over a random identifier.
func (f Fake) SHA1() string {
	digest := sha1.Sum([]byte(f.identifier())) //nolint:gosec // the digest only formats a fake value; nothing is verified by it
	return hex.EncodeToString(digest[:])
}

// SHA256 returns a digest in the shape of a SHA-256 hash, taken over a random identifier.
func (f Fake) SHA256() string {
	digest := sha256.Sum256([]byte(f.identifier()))
	return hex.EncodeToString(digest[:])
}

// B64 returns a text in the shape of a base64-encoded key or blob.
func (f Fake) B64() string {
	return base64.StdEncoding.EncodeToString(f.random(b64Bytes))
}

// JWT returns a token in the shape of a signed JWT. Its issuer is a host that is not
// delegated, and its signature is random in the length of an HMAC-SHA256 signature: no key
// verifies it.
func (f Fake) JWT() string {
	parts := []string{
		`{"alg":"HS256","typ":"JWT"}`,
		`{"iss":"` + f.Domain() + `"}`,
		string(f.random(sha256.Size)),
	}
	for i, part := range parts {
		parts[i] = base64.RawURLEncoding.EncodeToString([]byte(part))
	}
	return strings.Join(parts, ".")
}

// ISO8601 returns a moment of the response's past, within the window a fake record is
// dated by, in the format of RFC 3339.
func (f Fake) ISO8601() string {
	ago := time.Duration(f.rng.Int64N(pastWindow.Nanoseconds()))
	return f.now.Add(-ago).UTC().Format(time.RFC3339)
}

// addressKind is the kind of an address, which no source draws alone: a login of the response
// at the domain of the labyrinth, for the addresses of one organization stand at one domain.
// A placeholder asks for it as it does for the fake values, under "fake." and under "site.".
const addressKind = "email"

// fakeKinds are the fake values a placeholder asks for under "fake.", each by its kind.
var fakeKinds = map[string]func(Fake) string{
	"ipv4":     Fake.IPv4,
	"uuid":     Fake.UUID,
	"username": Fake.Username,
	"name":     Fake.Name,
	"domain":   Fake.Domain,
	"password": Fake.Password,
	"md5":      Fake.MD5,
	"sha1":     Fake.SHA1,
	"sha256":   Fake.SHA256,
	"b64":      Fake.B64,
	"jwt":      Fake.JWT,
	"iso8601":  Fake.ISO8601,
}

// Value returns the fake value of a kind, the part of a placeholder's name that follows
// "fake.", and false when it is not a kind the generator draws.
func (f Fake) Value(kind string) (string, bool) {
	draw, known := fakeKinds[kind]
	if !known {
		return "", false
	}
	return draw(f), true
}

// Word returns a random word of the response's generator.
func (f Fake) Word() uint64 {
	return f.rng.Uint64()
}

// random returns random bytes of the response's generator, drawn word by word.
func (f Fake) random(n int) []byte {
	var raw []byte
	for len(raw) < n {
		raw = binary.LittleEndian.AppendUint64(raw, f.rng.Uint64())
	}
	return raw[:n]
}

// identifier returns a random identifier, the input of a digest: a UUID, wide enough that
// the digest is the digest of no text anyone holds.
func (f Fake) identifier() string {
	return f.UUID()
}
