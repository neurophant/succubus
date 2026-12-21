// SPDX-License-Identifier: MIT

package generator

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1" //nolint:gosec // the digest is the name a repository of this kind gives its objects
	"encoding/hex"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// A list of references

// refNames are the references of the vocabulary a list of references names: the branches,
// the tags and the heads of the remote, each once.
var refNames = []string{
	"heads/main", "heads/develop", "heads/release/2026.11", "heads/release/2026.12", "heads/hotfix/prod-migration-2026",
	"heads/feature/billing-v2", "heads/feature/auth-oidc", "heads/feature/search-reindex", "heads/bugfix/cache-invalidation",
	"tags/v1.2.0", "tags/v1.2.1", "tags/v1.3.0", "tags/v1.4.0-rc.1", "tags/v2.0.0",
	"remotes/origin/HEAD", "remotes/origin/main", "remotes/origin/develop",
}

func openRefs(d *draft) {
	d.shuffle(len(refNames))
}

// refLine appends one line of a list of references: the name of the commit a reference
// holds and the name of the reference — one of the vocabulary, each once, then the pull
// requests of the repository, numbered as they came.
func (d *draft) refLine() {
	d.objectName(false)
	d.buf = append(d.buf, " refs/"...)
	if d.line < len(refNames) {
		d.buf = append(d.buf, refNames[d.order[d.line]]...)
		d.line++
	} else {
		d.buf = append(d.buf, "pull/"...)
		d.buf = strconv.AppendInt(d.buf, int64(d.nextID()), 10)
		if d.coin() {
			d.buf = append(d.buf, "/head"...)
		} else {
			d.buf = append(d.buf, "/merge"...)
		}
	}
	d.buf = append(d.buf, '\n')
}

// baitRef puts a reference to a backup before one line; its name carries the bait, a
// space of the bait becoming a dash, as a reference holds no space.
func baitRef(d *draft, record []byte) {
	d.objectName(false)
	d.buf = append(d.buf, " refs/heads/backup/"...)
	d.buf = append(d.buf, strings.ReplaceAll(d.bait, " ", "-")...)
	d.buf = append(d.buf, '\n')
	d.buf = append(d.buf, record...)
}

// The environment of an application, in JSON

// environmentSetting is one setting of an environment: its name, how its value is written
// and whether the value is a secret. A secret is shown masked or, as through a sanitizer
// that is off, as the fake it is.
type environmentSetting struct {
	name   string
	value  func(d *draft)
	secret bool
}

// The vocabulary of an environment.
var (
	environmentSources = []string{"applicationConfig: [classpath:/application-prod.properties]", "applicationConfig: [classpath:/application.yml]", "applicationConfig: [classpath:/application-staging.yml]", "systemEnvironment", "systemProperties"}
	serverPorts        = []string{"8080", "8443", "9090", "8000"}
	logLevels          = []string{"INFO", "INFO", "INFO", "WARN", "DEBUG", "ERROR"}
	exposures          = []string{"health,info", "health,info,env", "health,info,env,metrics", "*"}
)

var environmentSettings = []environmentSetting{
	{"server.port", func(d *draft) { d.buf = append(d.buf, d.pick(serverPorts)...) }, false},
	{"spring.datasource.url", func(d *draft) {
		d.buf = append(d.buf, "jdbc:postgresql://db."...)
		d.buf = append(d.buf, d.corporateHost()...)
		d.buf = append(d.buf, ':')
		d.buf = append(d.buf, d.pick(dbPorts)...)
		d.buf = append(d.buf, '/')
		d.buf = append(d.buf, d.pick(dbNames)...)
	}, false},
	{"spring.datasource.username", func(d *draft) { d.buf = append(d.buf, d.pick(dbUsers)...) }, false},
	{"spring.datasource.password", func(d *draft) {
		d.buf = append(d.buf, "fake-"...)
		d.hex(hashHex)
	}, true},
	{"spring.redis.host", func(d *draft) {
		d.buf = append(d.buf, "cache."...)
		d.buf = append(d.buf, d.corporateHost()...)
	}, false},
	{"spring.redis.password", func(d *draft) {
		d.buf = append(d.buf, "fake-"...)
		d.hex(hashHex)
	}, true},
	{"spring.security.oauth2.client.secret", func(d *draft) {
		d.buf = append(d.buf, "fake-"...)
		d.hex(hashHex)
	}, true},
	{"jwt.secret", func(d *draft) {
		d.buf = append(d.buf, FakeIssuer+"-"...)
		d.hex(hashHex)
	}, true},
	{"aws.access-key-id", func(d *draft) {
		d.buf = append(d.buf, "AKIAFAKE"...)
		d.text(awsKeyTail, upperAlnum)
	}, true},
	{"aws.s3.bucket", func(d *draft) {
		d.buf = append(d.buf, d.pick(bucketUses)...)
		d.buf = append(d.buf, '-')
		d.hex(hashHex / 2)
	}, false},
	{"kafka.bootstrap-servers", func(d *draft) {
		d.buf = append(d.buf, "kafka-1."...)
		d.buf = append(d.buf, d.corporateHost()...)
		d.buf = append(d.buf, ":9092,kafka-2."...)
		d.buf = append(d.buf, d.corporateHost()...)
		d.buf = append(d.buf, ":9092"...)
	}, false},
	{"management.endpoints.web.exposure.include", func(d *draft) { d.buf = append(d.buf, d.pick(exposures)...) }, false},
	{"logging.level.root", func(d *draft) { d.buf = append(d.buf, d.pick(logLevels)...) }, false},
	{"mail.smtp.host", func(d *draft) {
		d.buf = append(d.buf, "smtp."...)
		d.buf = append(d.buf, d.corporateHost()...)
	}, false},
}

func openActuator(d *draft) {
	d.buf = append(d.buf, `{"propertySources":[`...)
	d.section = -1
}

func closeActuator(d *draft, _ int) {
	d.buf = append(d.buf, `}}]}`...)
}

// actuatorRecord appends one record of the environment of an application: the head of a
// source of properties that begins, closing the source before it, or under the head one
// of the settings the source has not listed yet, with its value — after a comma when the
// head already holds one.
func (d *draft) actuatorRecord() {
	if d.line == len(d.order) {
		if d.section >= 0 {
			d.buf = append(d.buf, `}},`...)
		}
		d.section++
		d.shuffle(len(environmentSettings))
		d.buf = append(d.buf, `{"name":`...)
		d.buf = appendString(d.buf, environmentSources[d.section%len(environmentSources)])
		d.buf = append(d.buf, `,"properties":{`...)
		return
	}
	if d.line > 0 {
		d.buf = append(d.buf, ',')
	}
	setting := environmentSettings[d.order[d.line]]
	d.line++
	d.buf = appendString(d.buf, setting.name)
	d.buf = append(d.buf, `:{"value":`...)
	if setting.secret && d.coin() {
		d.buf = append(d.buf, `"******"`...)
	} else {
		d.buf = append(d.buf, '"')
		setting.value(d)
		d.buf = append(d.buf, '"')
	}
	d.buf = append(d.buf, '}')
}

// baitActuator puts a property named debug.note, whose value carries the bait, in place
// before one property, or as the first property of a source whose head is the record.
func baitActuator(d *draft, record []byte) {
	if record[0] == '"' || record[0] == ',' { // a property: the baited one stands before it
		if record[0] == ',' {
			record, d.buf = record[1:], append(d.buf, ',')
		}
		baitProperty(d)
		d.buf = append(d.buf, ',')
	}
	d.buf = append(d.buf, record...)
	if record[0] == '{' || record[0] == '}' { // the head of a source: the baited one is its first property
		baitProperty(d)
		d.buf = append(d.buf, ',')
	}
}

func baitProperty(d *draft) {
	d.buf = append(d.buf, `"debug.note":{"value":`...)
	d.buf = appendString(d.buf, d.bait)
	d.buf = append(d.buf, '}')
}

// A loose object of a repository

// The stream of a loose object is a zlib stream whose blocks are stored, not compressed:
// RFC 1950 gives a zlib stream a header of two bytes and a sum of four, and RFC 1951 a
// stored block a head of five bytes and at most 65535 bytes. The size of the stream is
// then a sum the maker knows before it writes anything, and the stream still inflates to
// the object.
const (
	zlibHead   = 2
	zlibSum    = 4
	storedHead = 5
	storedMost = 65535
)

// A tree of the labyrinth names at least three directories of the vocabulary and at most
// six: the owner's design decision.
const (
	childrenAtLeast = 3
	childrenAtMost  = 6
)

// entryTree is how a repository of this kind writes the entry of a directory in a tree.
const entryTree = "040000 tree "

// hexEven and hexOdd hold the digits a name of an object ends in when the object is a tree
// and when it is a commit: the last digit of the name decides the kind of the object
// served under it.
const (
	hexEven = "02468ace"
	hexOdd  = "13579bdf"
)

// gitStamp is the layout of the moment of a commit, as a repository of this kind prints it
// in the log of what a merge collects.
const gitStamp = "Mon Jan _2 15:04:05 2006 -0700"

// The vocabulary of an object's content: the names of its directories, subjects of a
// commit's message and the trailers such a message ends with.
var (
	objectDirs     = []string{"src", "internal", "pkg", "cmd", "docs", "deploy", "services", "migrations", "config", "tools"}
	commitMessages = []string{"Fix token refresh when the clock skews", "Move the nightly export to the queue", "Reject sessions of disabled users", "Bump the database driver", "Keep the audit of a role change", "Log the slow requests with their digest"}
	commitTrailers = []string{"Co-authored-by: ", "Signed-off-by: ", "Reviewed-by: "}
)

// objectKind returns the kind of the object a name names: a tree when the last digit of
// the name is even and a commit otherwise.
func objectKind(name string) (string, error) {
	digit, err := strconv.ParseUint(name[len(name)-1:], 16, 8)
	if err != nil {
		return "", fmt.Errorf("the name of an object %q does not end in a hexadecimal digit", name)
	}
	if digit%2 == 0 {
		return "tree", nil
	}
	return "commit", nil
}

// isTree says whether a name of the labyrinth names a tree.
func isTree(name string) bool {
	return strings.ContainsRune(hexEven, rune(name[len(name)-1]))
}

// objectName appends the name of an object of a kind: the digits of the generator, the
// last one among the digits that name that kind.
func (d *draft) objectName(tree bool) {
	d.hex(hashHex - 1)
	digits := hexOdd
	if tree {
		digits = hexEven
	}
	d.buf = append(d.buf, digits[d.rng.IntN(len(digits))])
}

// child returns the name of a child of an object: the digest of the object's name, the
// child's number and a running number, the first of them that names an object of the kind
// wanted.
func child(name string, tree bool, i int) string {
	for n := 0; ; n++ {
		sum := sha1.Sum([]byte(name + ":" + strconv.Itoa(i) + ":" + strconv.Itoa(n))) //nolint:gosec // the digest is the name a repository of this kind gives its objects
		candidate := hex.EncodeToString(sum[:])
		if isTree(candidate) == tree {
			return candidate
		}
	}
}

// looseObject makes a loose object of a repository: a tree when the last digit of the name
// asked for is even and a commit otherwise. A tree names children that are trees and a
// commit names its tree and its parent, every name a path of the labyrinth serves, so
// that the labyrinth runs on from every object. The object takes no bait.
func looseObject(w io.Writer, br BloatRequest, d *draft) (int64, error) {
	target := br.MinKB * bytesPerKB
	if br.MaxKB > br.MinKB {
		target += d.rng.IntN(br.MaxKB-br.MinKB+1) * bytesPerKB
	}
	name := br.Hash
	if name == "" {
		name = d.hexText(hashHex)
	}
	objectType, err := objectKind(name)
	if err != nil {
		return 0, err
	}
	content := (*draft).commitText
	if objectType == "tree" {
		content = (*draft).treeText
	}

	// The head of the object states the size of its content, so both settle together.
	length := objectLength(target)
	size, digits := length, len(strconv.Itoa(length))
	for {
		size = length - len(objectType) - len(" \x00") - digits
		if len(strconv.Itoa(size)) == digits {
			break
		}
		digits = len(strconv.Itoa(size))
	}

	stream := &bytes.Buffer{}
	writer, err := zlib.NewWriterLevel(stream, zlib.NoCompression)
	if err != nil {
		return 0, err
	}
	for _, part := range [][]byte{[]byte(objectType + " " + strconv.Itoa(size) + "\x00"), content(d, name, size)} {
		if _, err := writer.Write(part); err != nil {
			return 0, err
		}
	}
	if err := writer.Close(); err != nil {
		return 0, err
	}
	return whole(w, stream.Bytes())
}

// objectLength returns the least count of bytes whose stored zlib stream is at least as
// long as a target.
func objectLength(target int) int {
	for length := target - zlibHead - zlibSum - storedHead; ; length++ {
		blocks := (length + storedMost - 1) / storedMost
		if length+storedHead*blocks+zlibHead+zlibSum >= target {
			return length
		}
	}
}

// treeText returns the content of a tree: directories of the vocabulary, then as many more
// directories as fill the length, the last under a name of as many digits as are left.
func (d *draft) treeText(name string, length int) []byte {
	b := make([]byte, 0, length)
	d.shuffle(len(objectDirs))
	for i := range childrenAtLeast + d.rng.IntN(childrenAtMost-childrenAtLeast+1) {
		b = append(b, entryTree...)
		b = append(b, child(name, true, i)...)
		b = append(b, '\t')
		b = append(b, objectDirs[d.order[i]]...)
		b = append(b, '\n')
	}
	// An entry is widest under a name a word of the generator writes in hexadecimal.
	const widest = len(entryTree) + hashHex + len("\t\n") + hexDigitsPerWord
	for length-len(b) >= 2*widest {
		b = append(b, entryTree...)
		b = append(b, d.take(func(d *draft) { d.objectName(true) })...)
		b = append(b, '\t')
		b = append(b, d.hexText(hexDigitsPerWord)...)
		b = append(b, '\n')
	}
	rest := length - len(b) - len(entryTree) - hashHex - len("\t\n")
	b = append(b, entryTree...)
	b = append(b, d.take(func(d *draft) { d.objectName(true) })...)
	b = append(b, '\t')
	b = append(b, d.hexText(rest)...)
	return append(b, '\n')
}

// commitText returns the content of a commit: its tree, its parent, who wrote it and
// when, a subject; the entries of the log of what it merges fill the length, then the
// trailers, and a last line of leaders makes the length exact.
func (d *draft) commitText(name string, length int) []byte {
	b := make([]byte, 0, length)
	b = append(b, "tree "+child(name, true, 0)+"\nparent "+child(name, false, 1)+"\n"...)
	b = append(b, d.take(func(d *draft) { d.person("author") })...)
	b = append(b, d.take(func(d *draft) { d.person("committer") })...)
	b = append(b, "\n    "+d.pick(commitMessages)+"\n"...)
	b = d.filled(b, length, (*draft).logEntry)
	b = d.filled(b, length, (*draft).trailer)
	if rest := length - len(b); rest > 0 {
		b = append(b, strings.Repeat(".", rest-1)...)
		b = append(b, '\n')
	}
	return b
}

// filled appends to a content what a maker writes, as long as it fits in the length.
func (d *draft) filled(b []byte, length int, maker func(d *draft)) []byte {
	for {
		made := d.take(maker)
		if len(made) > length-len(b) {
			return b
		}
		b = append(b, made...)
	}
}

// address appends a person of the document: a name and a mailbox on the corporate domain.
func (d *draft) address() {
	d.buf = append(d.buf, d.fake.Name()...)
	d.buf = append(d.buf, " <"...)
	d.buf = append(d.buf, d.fake.Username()...)
	d.buf = append(d.buf, '@')
	d.buf = append(d.buf, d.corporateHost()...)
	d.buf = append(d.buf, '>')
}

// person appends who made a change of the repository: a name, a mailbox and the moment.
func (d *draft) person(role string) {
	d.buf = append(d.buf, role...)
	d.buf = append(d.buf, ' ')
	d.address()
	d.buf = append(d.buf, ' ')
	d.buf = append(d.buf, d.stamp(d.past(recentWindow), gitStamp)...)
	d.buf = append(d.buf, '\n')
}

// logEntry appends one entry of the log of what a commit merges: a commit of the
// labyrinth, its author, its date and the subject of its message.
func (d *draft) logEntry() {
	d.buf = append(d.buf, "commit "...)
	d.objectName(false)
	d.buf = append(d.buf, "\nAuthor: "...)
	d.address()
	d.buf = append(d.buf, "\nDate:   "...)
	d.buf = append(d.buf, d.stamp(d.past(recentWindow), gitStamp)...)
	d.buf = append(d.buf, "\n\n    "...)
	d.buf = append(d.buf, d.pick(commitMessages)...)
	d.buf = append(d.buf, "\n\n"...)
}

// trailer appends one trailer of the message of a commit: who took part in the change.
func (d *draft) trailer() {
	d.buf = append(d.buf, d.pick(commitTrailers)...)
	d.address()
	d.buf = append(d.buf, '\n')
}
