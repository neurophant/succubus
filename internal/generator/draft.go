// SPDX-License-Identifier: MIT

package generator

import (
	"bytes"
	"crypto/sha1" //nolint:gosec // the size of the digest only sets the width of an identifier
	"encoding/binary"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"math"
	"math/bits"
	"math/rand/v2"
	"slices"
	"strconv"
	"time"
	"unicode/utf8"
)

// The windows of the moments a document shows are the faker library's own defaults for a
// recent and for a past moment, as its Time.Recent and its Time.Past state them.
const (
	recentWindow = 30 * 24 * time.Hour
	pastYears    = 5 * 365 * 24 * time.Hour
)

// hexDigitsPerWord is how many hexadecimal digits a 64-bit word of the generator holds.
const hexDigitsPerWord = 16

// hashHex is the count of hexadecimal digits of a SHA-1 digest: the width of a hashed token in the
// documents.
const hashHex = sha1.Size * 2

// uuidHex is the count of hexadecimal digits of a UUID: RFC 4122 fixes its layout at
// sixteen bytes, in five groups with a dash between them.
const uuidHex = 32

// bcryptPrefix opens a password hash in the shape bcrypt writes them, at the work factor
// golang.org/x/crypto/bcrypt takes by default; bcryptHash is the count of characters that
// follow it.
const (
	bcryptPrefix = "$2a$10$"
	bcryptHash   = 53
)

// bcryptAlphabet is the alphabet bcrypt encodes a salt and a hash in.
const bcryptAlphabet = "./ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

// stampPlace holds the place of a timestamp until the document is closed; stampLayout
// fills it with the format of RFC 3339 to the millisecond; sqlStamp writes a moment the
// way a dump of a database does, without a zone.
const (
	stampPlace  = "0000-00-00T00:00:00.000Z"
	stampLayout = "2006-01-02T15:04:05.000Z"
	sqlStamp    = "2006-01-02 15:04:05"
)

// newDraft returns the draft of a document of a request, with the writer of its CSV records.
func newDraft(br BloatRequest) *draft {
	d := &draft{rng: NewRNG(br.Seed), fake: NewFake(br.Seed, br.Now), now: br.Now, bait: br.Bait, csvBuffer: &bytes.Buffer{}}
	d.csv = csv.NewWriter(d.csvBuffer)
	return d
}

// draft is a document being made: its bytes, where its records begin, the generator every
// choice comes from, and what one document keeps the same throughout.
type draft struct {
	rng       *rand.Rand
	fake      Fake
	now       time.Time
	bait      string
	buf       []byte        // the document so far
	starts    []int         // where each record begins
	clocks    []int         // where the timestamp of a record waits to be written
	stampBuf  []byte        // where a timestamp is formatted before it enters the document
	id        int           // the running identifier of the document
	host      string        // the corporate domain of the document, drawn at its first use
	style     int           // which application's log the document is
	section   int           // which section of a dump the next record belongs to; none yet is below zero
	order     []int         // the settings of the current section in the order the seed shuffled them
	line      int           // how many of them the section has got
	csv       *csv.Writer   // the writer of its CSV records
	csvBuffer *bytes.Buffer // where the writer of its CSV records writes
}

// pick returns one of a list, by the generator.
func (d *draft) pick(list []string) string {
	return list[d.rng.IntN(len(list))]
}

// coin answers yes or no with equal chances.
func (d *draft) coin() bool {
	return d.rng.IntN(2) == 0
}

// corporateHost returns the document's corporate domain, drawing it at the first use.
func (d *draft) corporateHost() string {
	if d.host == "" {
		d.host = d.fake.Domain()
	}
	return d.host
}

// nextID returns the next identifier of the document, skipping one now and then.
func (d *draft) nextID() int {
	d.id++
	if d.coin() {
		d.id++
	}
	return d.id
}

// hex appends a number of hexadecimal digits of the generator.
func (d *draft) hex(digits int) {
	start := len(d.buf)
	for left := digits; left > 0; left -= hexDigitsPerWord {
		var word [hexDigitsPerWord / 2]byte
		binary.BigEndian.PutUint64(word[:], d.rng.Uint64())
		d.buf = hex.AppendEncode(d.buf, word[:])
	}
	d.buf = d.buf[:start+digits]
}

// uuid appends a version 4 UUID of the generator.
func (d *draft) uuid() {
	var raw [uuidHex / 2]byte // the sixteen bytes of a UUID
	binary.LittleEndian.PutUint64(raw[:bits.UintSize/8], d.rng.Uint64())
	binary.LittleEndian.PutUint64(raw[bits.UintSize/8:], d.rng.Uint64())
	raw[6] = raw[6]&0x0f | 0x40 // version 4
	raw[8] = raw[8]&0x3f | 0x80 // the variant RFC 4122 names

	var text [uuidHex + 4]byte // the digits and the four dashes
	hex.Encode(text[0:8], raw[0:4])
	text[8] = '-'
	hex.Encode(text[9:13], raw[4:6])
	text[13] = '-'
	hex.Encode(text[14:18], raw[6:8])
	text[18] = '-'
	hex.Encode(text[19:23], raw[8:10])
	text[23] = '-'
	hex.Encode(text[24:], raw[10:])
	d.buf = append(d.buf, text[:]...)
}

// The second of the three networks RFC 1918 reserves for private use starts at the
// address 172.16.0.0 and covers the second octets from sixteen up to thirty-one.
const (
	rfc1918SecondFirst = 16
	rfc1918SecondSpan  = 16
)

// ipv4 appends an address of one of the three networks RFC 1918 reserves for private
// use, each octet being a whole byte's worth.
func (d *draft) ipv4() {
	b := d.buf
	octet := func() { b = strconv.AppendInt(b, int64(d.rng.IntN(math.MaxUint8+1)), 10) }
	switch d.rng.IntN(3) {
	case 0:
		b = append(b, "10."...)
		octet()
		b = append(b, '.')
		octet()
		b = append(b, '.')
		octet()
	case 1:
		b = append(b, "172."...)
		b = strconv.AppendInt(b, int64(rfc1918SecondFirst+d.rng.IntN(rfc1918SecondSpan)), 10)
		b = append(b, '.')
		octet()
		b = append(b, '.')
		octet()
	default:
		b = append(b, "192.168."...)
		octet()
		b = append(b, '.')
		octet()
	}
	d.buf = b
}

// past returns a moment of the document's past, within a window.
func (d *draft) past(window time.Duration) time.Time {
	ago := time.Duration(d.rng.Int64N(int64(window)))
	return d.now.Add(-ago).UTC()
}

// moment appends a moment of the document's past, within a window, in the layout of the
// document's timestamps.
func (d *draft) moment(window time.Duration) {
	d.buf = append(d.buf, d.stamp(d.past(window), stampLayout)...)
}

// stamp formats a moment in a layout apart from the document and returns what it wrote.
// The formatter of the standard library writes all nine digits of the nanoseconds into the
// bytes it has and keeps only the digits the layout asks for in what it returns: what it
// leaves past its end never enters the document.
func (d *draft) stamp(at time.Time, layout string) []byte {
	d.stampBuf = at.AppendFormat(d.stampBuf[:0], layout)
	return d.stampBuf
}

// bcrypt appends a password hash in the shape bcrypt writes them: random in its salt and
// its hash, so that it fits no password.
func (d *draft) bcrypt() {
	d.buf = append(d.buf, bcryptPrefix...)
	// The alphabet holds sixty-four characters: six bits of a word choose one, and a word holds
	// as many characters as fit in it.
	const bitsPerChar = 6
	const perWord = bits.UintSize / bitsPerChar
	for left := bcryptHash; left > 0; left -= perWord {
		word := d.rng.Uint64()
		for i := 0; i < perWord && i < left; i++ {
			d.buf = append(d.buf, bcryptAlphabet[word&(1<<bitsPerChar-1)])
			word >>= bitsPerChar
		}
	}
}

// sqlMoment appends a moment of the document's past in the layout of a database's
// timestamps.
func (d *draft) sqlMoment(window time.Duration) {
	d.buf = append(d.buf, d.stamp(d.past(window), sqlStamp)...)
}

// clock leaves the place of a timestamp in the document and remembers it.
func (d *draft) clock() {
	d.clocks = append(d.clocks, len(d.buf))
	d.buf = append(d.buf, stampPlace...)
}

// closeClocks fills the places of the timestamps with moments of the document's recent
// past, the earliest first, so that the lines of a log read in their order.
func (d *draft) closeClocks() {
	moments := make([]int64, len(d.clocks))
	window := int64(recentWindow)
	for i := range moments {
		moments[i] = d.now.UnixNano() - d.rng.Int64N(window)
	}
	slices.Sort(moments)
	for i, at := range d.clocks {
		stamp := d.stamp(time.Unix(0, moments[i]).UTC(), stampLayout)
		copy(d.buf[at:at+len(stampPlace)], stamp)
	}
}

// shuffle puts the numbers of the entries of a section that begins in the order the seed
// shuffles them, and starts the section's count of lines from the start.
func (d *draft) shuffle(n int) {
	d.order = d.order[:0]
	for i := range n {
		d.order = append(d.order, i)
	}
	d.rng.Shuffle(n, func(i, j int) { d.order[i], d.order[j] = d.order[j], d.order[i] })
	d.line = 0
}

// take returns what a maker writes to the document apart from it, leaving the document as
// it was; what it returns stands until the document is written to again.
func (d *draft) take(maker func(d *draft)) []byte {
	start := len(d.buf)
	maker(d)
	written := d.buf[start:]
	d.buf = d.buf[:start]
	return written
}

// appendString appends a string as a JSON string: as it is when nothing in it needs
// escaping, and through the encoder of the standard library otherwise.
func appendString(b []byte, s string) []byte {
	plain := true
	for i := 0; i < len(s); i++ {
		if c := s[i]; c < 0x20 || c >= utf8.RuneSelf || c == '"' || c == '\\' {
			plain = false
			break
		}
	}
	if !plain {
		quoted, _ := json.Marshal(s) // a string always marshals
		s = string(quoted[1 : len(quoted)-1])
	}
	b = append(b, '"')
	return append(append(b, s...), '"')
}

// csvRow appends a record of a CSV document, quoted as the format of CSV wants it.
func (d *draft) csvRow(fields []string) {
	d.csvBuffer.Reset()
	_ = d.csv.Write(fields) // a record written into a buffer never fails
	d.csv.Flush()
	d.buf = append(d.buf, d.csvBuffer.Bytes()...)
}

// hexText returns a number of hexadecimal digits of the generator as text.
func (d *draft) hexText(digits int) string {
	start := len(d.buf)
	d.hex(digits)
	text := string(d.buf[start:])
	d.buf = d.buf[:start]
	return text
}

// text appends a number of characters of an alphabet, by the generator.
func (d *draft) text(n int, alphabet string) {
	for range n {
		d.buf = append(d.buf, alphabet[d.rng.IntN(len(alphabet))])
	}
}
