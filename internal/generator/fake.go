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
	"strings"
	"time"

	"github.com/jaswdr/faker/v2"
)

// FakeIssuer names the issuer of every fake token the generator makes: who reads one sees
// at once that it is a fake.
const FakeIssuer = "succubus-fake"

// fakeMarker stands before the random part of a generated password, so that no password
// the generator makes can be taken for a real one.
const fakeMarker = "fake-"

// b64Bytes is the number of random bytes behind a fake base64 value, thirty-two
// characters once encoded: the owner's design decision.
const b64Bytes = 24

// pastWindow is how far back the fake moment of a response lies: the owner's design
// decision.
const pastWindow = 180 * 24 * time.Hour

// safeTLD are the top-level domains a generated host ends with. None of them is
// delegated in the public root, so no generated address reaches a real party.
var safeTLD = []string{"example", "internal", "corp", "local"}

// Fake draws the fake values of one response. Nothing it draws can be taken for a real
// secret or lead to a real third party: an address is private, a host stands under a
// top-level domain that is not delegated, and a secret names itself a fake.
type Fake struct {
	faker faker.Faker
	rng   *rand.Rand
	now   time.Time
}

// NewFake returns the fake values of one response, drawn from the generators of its seed
// and dated by its moment.
func NewFake(seed uint64, now time.Time) Fake {
	return Fake{faker: NewFaker(seed), rng: NewRNG(seed), now: now}
}

// IPv4 returns an address of a private network only: the ranges reserved for private use
// by RFC 1918.
func (f Fake) IPv4() string {
	return f.faker.Internet().LocalIpv4()
}

// UUID returns an identifier in the shape of a version 4 UUID.
func (f Fake) UUID() string {
	return f.faker.UUID().V4()
}

// Username returns a login in the shape an application gives its users.
func (f Fake) Username() string {
	return f.faker.Internet().User()
}

// Name returns a person's name: a first name and a last name of the vocabulary. The name
// the faker library puts together itself builds a replacer of strings on every call, more
// than a document of thousands of names can afford.
func (f Fake) Name() string {
	person := f.faker.Person()
	return person.FirstName() + " " + person.LastName()
}

// Domain returns a host under a top-level domain that is not delegated.
func (f Fake) Domain() string {
	label, _, _ := strings.Cut(f.faker.Internet().Domain(), ".")
	return label + "." + f.faker.RandomStringElement(safeTLD)
}

// Email returns an address at a host that is not delegated.
func (f Fake) Email() string {
	return f.faker.Internet().User() + "@" + f.Domain()
}

// DictionaryWord returns a word of the dictionary the fake values draw their words from:
// the word list of the faker library.
func (f Fake) DictionaryWord() string {
	return f.faker.Lorem().Word()
}

// Password returns a password that names itself a fake before its random part. The
// random part is a word: none of its characters breaks the quoting of a format the
// password is rendered into.
func (f Fake) Password() string {
	return fakeMarker + f.DictionaryWord()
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

// JWT returns a token in the shape of a signed JWT. Its issuer names it a fake, and its
// signature is random in the length of an HMAC-SHA256 signature: no key verifies it.
func (f Fake) JWT() string {
	parts := []string{
		`{"alg":"HS256","typ":"JWT"}`,
		`{"iss":"` + FakeIssuer + `"}`,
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

// fakeKinds are the fake values a placeholder asks for under "fake.", each by its kind.
var fakeKinds = map[string]func(Fake) string{
	"ipv4":     Fake.IPv4,
	"uuid":     Fake.UUID,
	"email":    Fake.Email,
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

// identifier returns a random identifier: the input of a digest, wide enough that the
// digest fits no text anyone holds.
func (f Fake) identifier() string {
	return f.faker.UUID().V4()
}
