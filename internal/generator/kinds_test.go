// SPDX-License-Identifier: MIT

package generator

import (
	"bytes"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"maps"
	"net"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// shareTolerance is how far the share of a level or of the stack traces over the lines of
// one document may stand from the share decided. Over the thousands of lines of the
// largest document the spread of a share is about a hundredth: five hundredths is far
// beyond it and near enough to tell a line drawn by another share.
const shareTolerance = 0.05

// listedUser is one user of a listing of users as the document writes it, and userListing
// is the listing around them.
type listedUser struct {
	ID           int     `json:"id"`
	UUID         string  `json:"uuid"`
	Username     string  `json:"username"`
	Name         string  `json:"name"`
	Email        string  `json:"email"`
	Role         string  `json:"role"`
	MFAEnabled   bool    `json:"mfa_enabled"`
	CreatedAt    string  `json:"created_at"`
	LastLoginAt  string  `json:"last_login_at"`
	LastLoginIP  string  `json:"last_login_ip"`
	PasswordHash string  `json:"password_hash"`
	APIKey       *string `json:"api_key"`
	Note         string  `json:"note"`
}

type userListing struct {
	Data    []listedUser `json:"data"`
	Total   int          `json:"total"`
	Page    int          `json:"page"`
	PerPage int          `json:"per_page"`
}

func TestUsersJSON_Valid(t *testing.T) {
	br := request("users_json", documentSizes[0], 0)
	out := generate(t, br)
	require.True(t, json.Valid(out), "the listing is valid JSON")

	var listing userListing
	require.NoError(t, json.Unmarshal(out, &listing), "every field is of its type")
	require.NotEmpty(t, listing.Data)
	assert.Equal(t, len(listing.Data), listing.Total)
	assert.Equal(t, len(listing.Data), listing.PerPage)
	assert.Equal(t, 1, listing.Page)

	domains := map[string]bool{}
	noted, last := 0, 0
	for _, user := range listing.Data {
		assert.Greater(t, user.ID, last, "the identifiers grow")
		last = user.ID

		raw, err := hex.DecodeString(strings.ReplaceAll(user.UUID, "-", ""))
		require.NoError(t, err, "the UUID %q", user.UUID)
		require.Len(t, raw, uuidHex/2)

		_, domain, ok := strings.Cut(user.Email, "@")
		require.True(t, ok, "the address %q", user.Email)
		assertHostUnder(t, domain)
		domains[domain] = true
		login, _, _ := strings.Cut(user.Email, "@")
		assert.Equal(t, user.Username, login, "the address of a user is their login at the domain")
		given, family, _ := strings.Cut(user.Name, " ")
		given, family = strings.ToLower(given), strings.ToLower(family)
		assert.True(t, slices.Contains([]string{given + "." + family, given + family, given + "_" + family, given[:1] + family}, user.Username),
			"the login %q is written from the name %q", user.Username, user.Name)
		assert.Contains(t, roles, user.Role)

		_, err = time.Parse(stampLayout, user.CreatedAt)
		assert.NoError(t, err)
		_, err = time.Parse(stampLayout, user.LastLoginAt)
		assert.NoError(t, err)

		ip := net.ParseIP(user.LastLoginIP)
		require.NotNil(t, ip, "the address of the last login %q", user.LastLoginIP)
		assert.True(t, ip.IsPrivate(), "the address of the last login %s", ip)

		assert.True(t, strings.HasPrefix(user.PasswordHash, bcryptPrefix), "the hash of the password %q", user.PasswordHash)
		assert.Len(t, user.PasswordHash, len(bcryptPrefix)+bcryptHash)
		if user.APIKey != nil {
			assert.True(t, strings.HasPrefix(*user.APIKey, apiKeyMarker), "the API key %q opens with its kind", *user.APIKey)
		}
		if user.Note != "" {
			assert.Equal(t, bait, user.Note)
			noted++
		}
	}
	site := newSiteNames(br.SiteSeed, br.Now, br.Domains)
	host, known := site.Value("site.domain")
	require.True(t, known)
	assert.Equal(t, map[string]bool{host: true}, domains, "the addresses of one organization, at the domain of the labyrinth")
	assert.Equal(t, 1, noted, "the bait in one user")
}

var (
	logHeadShape  = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z) (INFO |DEBUG|WARN |ERROR) \[([^\]]+)\] (\S+) - (.*)$`)
	logFrameShape = regexp.MustCompile(`^\tat [^:(]+\(.*\)$`)
	logCauseShape = regexp.MustCompile(`^(java|org|javax)\.[a-z.]+[A-Za-z]*Exception: `)
	logBaitShape  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z DEBUG \[auth\] (.*)$`)
)

func TestAppLog_Reads(t *testing.T) {
	br := request("app_log", documentSizes[len(documentSizes)-1], 0)
	out := string(generate(t, br))
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")

	labyrinth := newDraft(br)
	labyrinth.chooseLogFamily()
	assert.NotContains(t, labyrinth.loggers, "@", "no logger holds a token of the company")
	assert.NotContains(t, labyrinth.loggers, "^", "no logger holds a token of the company")

	var style *logStyle
	var last time.Time
	counts := map[string]int{}
	limits := map[string]bool{}
	heads, traces, baited := 0, 0, 0
	inOrder := func(stamp string, i int) {
		at, err := time.Parse(stampLayout, stamp)
		require.NoError(t, err)
		assert.False(t, at.Before(last), "line %d is earlier than the one before it", i)
		last = at
	}
	for i, line := range lines {
		switch {
		case strings.HasPrefix(line, "\tat "):
			require.Regexp(t, logFrameShape, line)
			assert.True(t, frameOf(strings.TrimPrefix(line, "\tat "), labyrinth.frames), "the frame %q is written from the frames of the labyrinth", line)
		case logCauseShape.MatchString(line):
			traces++
		case logBaitShape.MatchString(line):
			baitedLine := logBaitShape.FindStringSubmatch(line)
			assert.Equal(t, bait, baitedLine[1], "the line that carries the bait")
			inOrder(strings.TrimSuffix(line, " DEBUG [auth] "+bait), i)
			baited++
		default:
			m := logHeadShape.FindStringSubmatch(line)
			require.NotNil(t, m, "the head of a line: %q", line)
			inOrder(m[1], i)
			heads++
			if style == nil {
				style = &logStyles[slices.IndexFunc(logStyles, func(s logStyle) bool { return slices.Contains(s.threads, m[3]) })]
				require.NotNil(t, style, "the thread %q", m[3])
			}
			assert.Contains(t, style.threads, m[3], "the log of one application for the document")
			assert.Contains(t, labyrinth.loggers, m[4], "the log names the company of the labyrinth, in its own packages")
			counts[strings.TrimSpace(m[2])]++
			if retry := logRetryShape.FindStringSubmatch(m[5]); retry != nil {
				limits[retry[1]] = true
			}
		}
	}

	shares := map[string]float64{
		strings.TrimSpace(levelInfo):  float64(infoUntil) / hundred,
		strings.TrimSpace(levelDebug): float64(debugUntil-infoUntil) / hundred,
		strings.TrimSpace(levelWarn):  float64(warnUntil-debugUntil) / hundred,
		strings.TrimSpace(levelError): float64(hundred-warnUntil) / hundred,
	}
	for level, share := range shares {
		assert.InDelta(t, share, float64(counts[level])/float64(heads), shareTolerance, "the share of %s", level)
	}
	assert.InDelta(t, float64(traceShare)/hundred, float64(traces)/float64(heads), shareTolerance, "the share of the stack traces")
	assert.Equal(t, 1, baited, "the bait in one line")
	assert.NotContains(t, strings.ToLower(out), "acme", "the company is the labyrinth's own")
	require.Len(t, limits, 1, "one limit of retries for the log")
	assert.Equal(t, []string{strconv.Itoa(logRetries)}, slices.Sorted(maps.Keys(limits)), "the limit the log keeps")
}

// TestAppLog_Timeline reads the parts of a log as one timeline: the lines of a part lie in
// the hour of its window, the window of a part opens where the one before it closed, the
// newest part ends with the hour that runs, and a part beyond the day the log keeps stands
// in the window of the last.
func TestAppLog_Timeline(t *testing.T) {
	stamps := func(part int, seed uint64) (first, last time.Time) {
		br := request("app_log", documentSizes[0], seed)
		br.Part = part
		var read []time.Time
		for _, line := range strings.Split(string(generate(t, br)), "\n") {
			if m := logHeadShape.FindStringSubmatch(line); m != nil {
				at, err := time.Parse(stampLayout, m[1])
				require.NoError(t, err)
				read = append(read, at)
			}
		}
		require.NotEmpty(t, read, "part %d carries lines of a head", part)
		return read[0], read[len(read)-1]
	}
	closes := func(part int) time.Time {
		held := min(max(part, 1), logPartsHeld)
		return moment.Truncate(logPart).Add(-time.Duration(logPartsHeld-held) * logPart)
	}

	none, beyond := 0, logPartsHeld+1
	for _, part := range []int{none, 1, 2, logPartsHeld, beyond} {
		opens := closes(part).Add(-logPart)
		first, last := stamps(part, 0)
		assert.False(t, first.Before(opens), "part %d opens in its window", part)
		assert.False(t, last.Before(first), "part %d reads in its order", part)
		assert.True(t, last.Before(closes(part)), "part %d closes in its window", part)
		otherFirst, otherLast := stamps(part, documentSeeds)
		assert.False(t, otherFirst.Before(opens) || !otherLast.Before(closes(part)), "part %d lies in the same window at another seed", part)
	}
	_, lastOfOne := stamps(1, 0)
	firstOfTwo, _ := stamps(2, 0)
	assert.False(t, firstOfTwo.Before(lastOfOne), "the second part opens no earlier than the first closed")
	for part := 1; part < logPartsHeld; part++ {
		assert.Equal(t, closes(part), closes(part+1).Add(-logPart), "the window of part %d ends where the next opens", part)
	}
	assert.Equal(t, closes(1), closes(none), "a document that is no part lies in the window of the first")
	assert.Equal(t, closes(logPartsHeld), closes(beyond), "a part beyond the day lies in the window of the last")
	assert.Equal(t, moment.Truncate(logPart), closes(logPartsHeld), "the newest part ends with the hour that runs")
}

var listingKeyShape = regexp.MustCompile(`^[a-z/]+/[0-9]{4}/[0-9]{2}/[a-z]+-[0-9]{4}-[0-9]{2}-[0-9]{2}\.[a-z.]+$`)

func TestListing_Reads(t *testing.T) {
	out := generate(t, request("csv", documentSizes[0], 0))
	rows, err := csv.NewReader(bytes.NewReader(out)).ReadAll()
	require.NoError(t, err)
	columns := strings.Split(strings.TrimSuffix(listingHead, "\n"), ",")
	require.Equal(t, columns, rows[0])

	noted := 0
	var previous *uint64
	sizes := map[uint64]bool{}
	for _, row := range rows[1:] {
		require.Len(t, row, len(columns))
		assert.Regexp(t, listingKeyShape, row[0])
		size, err := strconv.ParseUint(row[1], 10, 64)
		require.NoError(t, err, "the size %q", row[1])
		assert.GreaterOrEqual(t, size, listingLeast, "the size %d", size)
		assert.Less(t, size, listingMost, "the size %d", size)
		if previous != nil {
			assert.NotEqual(t, *previous, size, "two objects of one size in a row")
		}
		previous = &size
		sizes[size] = true
		_, err = time.Parse(time.RFC3339, row[2])
		assert.NoError(t, err, "the moment %q", row[2])

		tag := listingTagShape.FindStringSubmatch(row[3])
		require.NotNil(t, tag, "the tag %q: the digest of the object, with the count of its parts after a dash when it was put in parts", row[3])
		if size < multipartFrom {
			assert.Empty(t, tag[2], "an object of %d bytes was not put in parts", size)
		} else {
			parts := (size + partBytes - 1) / partBytes
			assert.Equal(t, strconv.FormatUint(parts, 10), tag[2], "the parts of an object of %d bytes", size)
		}
		assert.Contains(t, listingKeep, row[4])
		if row[5] == bait {
			noted++
		} else {
			assert.Contains(t, listingNotes, row[5])
		}
	}
	assert.Equal(t, 1, noted, "the bait in one object")
	assert.Len(t, sizes, len(rows)-1, "the sizes are spread over their range, not a handful of round numbers")
	assert.LessOrEqual(t, int(largestMultipart), partsAnUploadTakes, "the greatest object takes fewer parts than the most an upload takes")
}

func TestEnvDump_Reads(t *testing.T) {
	out := string(generate(t, request("env_dump", documentSizes[len(documentSizes)-1], 0)))
	var titles, listed []string
	noted := 0
	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		if title, ok := strings.CutPrefix(line, "# ---- "); ok {
			title, ok = strings.CutSuffix(title, " ----")
			require.True(t, ok, "the title of a section: %q", line)
			titles = append(titles, title)
			continue
		}
		if line == "DEBUG_NOTE="+bait {
			noted++
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		require.True(t, ok, "a setting of the dump: %q", line)
		assert.Regexp(t, `^[A-Z0-9_]+$`, key)
		assert.NotEmpty(t, value)
		listed = append(listed, key)
	}

	var programme []string
	for _, section := range dumpSections(newDraft(request("env_dump", 0, 0))) {
		programme = append(programme, section.title)
	}
	assert.Equal(t, programme, titles, "the sections in their order, each once")
	sorted := slices.Clone(listed)
	slices.Sort(sorted)
	assert.Len(t, slices.Compact(sorted), len(sorted), "the dump names a setting once")
	flags := 0
	for _, key := range listed {
		if flagNameShape.MatchString(key) {
			flags++
		}
	}
	assert.Positive(t, flags, "the flags of the services go on where the settings of the platform end")
	assert.Equal(t, 1, noted, "the bait in one line")
}

var (
	actuatorPropertyShape = regexp.MustCompile(`"([^"\\]+)":\{"value":`)
	logRetryShape         = regexp.MustCompile(`^Retry [0-9]+/([0-9]+) `)
	listingTagShape       = regexp.MustCompile(`^([0-9a-f]{32})(?:-([1-9][0-9]*))?$`)
	flagNameShape         = regexp.MustCompile(`^[A-Z]+_FEATURE_[A-Z]+_[A-Z]+$`)
)

// frameOf says whether a frame of a stack trace is written from one of the frames given: the
// place of the line of the file, where the frame holds it, is filled with a number.
func frameOf(frame string, frames []string) bool {
	return slices.ContainsFunc(frames, func(held string) bool {
		before, after, place := strings.Cut(held, "%s")
		if !place {
			return frame == held
		}
		if !strings.HasPrefix(frame, before) || !strings.HasSuffix(frame, after) {
			return false
		}
		_, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(frame, before), after))
		return err == nil
	})
}

// envOfPropertySources is the environment of an application as its JSON names it: the
// sources of properties, each with its settings and their values.
type envOfPropertySources struct {
	PropertySources []struct {
		Name       string `json:"name"`
		Properties map[string]struct {
			Value string `json:"value"`
		} `json:"properties"`
	} `json:"propertySources"`
}

func TestActuatorEnv_Reads(t *testing.T) {
	raw := generate(t, request("actuator_env", documentSizes[0], 0))
	require.True(t, json.Valid(raw), "the environment is valid JSON")
	out := string(raw)

	env := envOfPropertySources{}
	require.NoError(t, json.Unmarshal(raw, &env))
	require.NotEmpty(t, env.PropertySources)

	labyrinth := newDraft(request("actuator_env", 0, 0))
	labyrinth.chooseLogFamily()
	var sources, known []string
	programme := actuatorSources(labyrinth)
	for _, source := range programme {
		sources = append(sources, source.title)
		known = append(known, namesOf([]envSection{source})...)
	}
	masked := maskedSettings(programme)
	var names []string
	for _, source := range env.PropertySources {
		names = append(names, source.Name)
	}
	assert.Equal(t, sources, names, "the sources of properties in their order, each once")

	noted, maskedCount, visible := 0, 0, 0
	for _, source := range env.PropertySources {
		require.NotEmpty(t, source.Properties, "a source holds properties")
		for name, property := range source.Properties {
			if name == "debug.note" {
				assert.Equal(t, bait, property.Value, "the property that carries the bait")
				noted++
				continue
			}
			assert.True(t, slices.Contains(known, name) || flagNameShape.MatchString(name), "the setting %q is one the source lists", name)
			switch {
			case !masked[name]:
				assert.NotEqual(t, maskedWith, property.Value, "the value of %s is no secret", name)
			case property.Value == maskedWith:
				maskedCount++
			default:
				assert.NotEmpty(t, property.Value, "the value of the secret %s", name)
				visible++
			}
		}
	}
	assert.Equal(t, 1, noted, "the bait in one property")
	assert.Equal(t, 0, maskedCount*visible, "the sanitizer is on for the whole document or off for it: every secret is masked or none")

	// The decision is the document's own: over documents it falls both ways.
	// A document is read into a value of its own: a decoder keeps in a map the entries it
	// read before, and the secrets of the document before would be counted again.
	secretsOf := func(raw []byte) (masked, visible int) {
		var document envOfPropertySources
		require.NoError(t, json.Unmarshal(raw, &document))
		for _, source := range document.PropertySources {
			for name, property := range source.Properties {
				switch {
				case !maskedSettings(programme)[name]:
				case property.Value == maskedWith:
					masked++
				default:
					visible++
				}
			}
		}
		return masked, visible
	}
	on, off := 0, 0
	for seed := range uint64(8) {
		masked, visible := secretsOf(generate(t, request("actuator_env", documentSizes[0], seed)))
		assert.Equal(t, 0, masked*visible, "seed %d: every secret is masked or none", seed)
		if masked > 0 {
			on++
		} else if visible > 0 {
			off++
		}
	}
	assert.Positive(t, on, "documents with the sanitizer on")
	assert.Positive(t, off, "documents with the sanitizer off")

	// A source lists a setting once. The names are read as they stand in the document: a
	// reader of JSON keeps one of two settings of a name.
	body := strings.TrimSuffix(strings.TrimPrefix(out, `{"propertySources":[`), `}}]}`)
	for i, source := range strings.Split(body, `},{"name":`) {
		var listed []string
		for _, match := range actuatorPropertyShape.FindAllStringSubmatch(source, -1) {
			listed = append(listed, match[1])
		}
		slices.Sort(listed)
		assert.Len(t, slices.Compact(listed), len(listed), "the source %d lists each setting once", i)
	}
	assertNoMarker(t, out)
}

// TestActuatorEnv_Valid reads that the environment of an application is valid JSON
// whatever the seed and the size.
func TestActuatorEnv_Valid(t *testing.T) {
	for _, kb := range documentSizes {
		for seed := range documentSeeds {
			require.True(t, json.Valid(generate(t, request("actuator_env", kb, uint64(seed)))), "%d KB, seed %d", kb, seed)
		}
	}
}

// TestActuatorEnv_BaitOpensSource reads the document that ends with the bait as the only
// property of the source that opened last: the source closes whole, and the document with it.
func TestActuatorEnv_BaitOpensSource(t *testing.T) {
	d := newDraft(request("actuator_env", 0, 0))
	openActuator(d)
	for {
		before := len(d.buf)
		d.actuatorRecord()
		if record := d.buf[before:]; record[0] == '{' || record[0] == '}' { // the head of a source
			d.buf = d.buf[:before]
			baitActuator(d, record)
			break
		}
	}
	closeActuator(d, 0)
	require.True(t, json.Valid(d.buf), "the environment is valid JSON: %s", d.buf[len(d.buf)-120:])
	assert.Contains(t, string(d.buf), `,"properties":{"debug.note":{"value":"`+bait+`"}}}]}`)
}

func TestSQLDump_Reads(t *testing.T) {
	out := string(generate(t, request("sql_dump", documentSizes[0], 0)))
	require.True(t, strings.HasPrefix(out, dumpOpen))
	require.True(t, strings.HasSuffix(out, dumpShut))

	var tables []string
	for _, table := range dumpTables {
		_, rest, _ := strings.Cut(table.insert, "public.")
		name, _, _ := strings.Cut(rest, " ")
		tables = append(tables, name)
	}

	statements, commented := 0, 0
	for _, line := range strings.Split(strings.TrimSuffix(out, dumpShut), "\n") {
		switch {
		case line == "":
		case line == "-- "+bait:
			commented++
		case strings.HasPrefix(line, "INSERT INTO public."):
			table, _, _ := strings.Cut(strings.TrimPrefix(line, "INSERT INTO public."), " ")
			assert.Contains(t, tables, table)
			require.True(t, strings.HasSuffix(line, ");"), "a statement ends as the tool of a database writes it")
			_, values, _ := strings.Cut(line, " VALUES ")
			tuples := strings.Count(values, "(")
			assert.GreaterOrEqual(t, tuples, tuplesAtLeast, "the tuples of an INSERT into %s", table)
			assert.LessOrEqual(t, tuples, tuplesAtMost, "the tuples of an INSERT into %s", table)
			statements++
		default:
			assert.True(t, strings.HasPrefix(line, "--") || strings.HasPrefix(line, "SET ") || strings.HasPrefix(line, "CREATE TABLE ") || strings.HasPrefix(line, "    ") || line == ");", "a line of a dump: %q", line)
		}
	}
	assert.Positive(t, statements)
	assert.Equal(t, 1, commented, "the bait in one comment")
}

// TestSQLDump_SessionEndsAfterItBegan reads the tuples of the sessions: a session ends its
// lifetime after it began — an attacker that counts the rows of a dump reads a session that
// ended before it began as data made up.
func TestSQLDump_SessionEndsAfterItBegan(t *testing.T) {
	out := string(generate(t, request("sql_dump", documentSizes[len(documentSizes)-1], 0)))
	tuple := regexp.MustCompile(`\(\d+,\d+,'[^']*','[^']*','[^']*','([^']*)','([^']*)'\)`)
	sessions := 0
	for _, line := range strings.Split(out, "\n") {
		if !strings.HasPrefix(line, "INSERT INTO public.sessions ") {
			continue
		}
		for _, found := range tuple.FindAllStringSubmatch(line, -1) {
			began, err := time.Parse(sqlStamp, found[1])
			require.NoError(t, err)
			ended, err := time.Parse(sqlStamp, found[2])
			require.NoError(t, err)
			assert.Equal(t, began.Add(sessionLife), ended, "a session ends its lifetime after it began")
			sessions++
		}
	}
	assert.Positive(t, sessions, "the tuples of the sessions")
}

// The shapes of what must never lead out of the documents, and of what stands in the shape
// of its kind.
var (
	corporaIPv4     = regexp.MustCompile(`\b(?:[0-9]{1,3}\.){3}[0-9]{1,3}\b`)
	corporaURL      = regexp.MustCompile(`[a-z][a-z0-9+.-]*://(?:[a-z0-9._~-]+(?::[^@/]*)?@)?([a-z0-9.-]+)`)
	corporaMail     = regexp.MustCompile(`@([a-z0-9.-]+)`)
	corporaLocal    = regexp.MustCompile(`[a-z0-9._%+-]+@`) // the local part of an address: a login with a dot in it is no host
	corporaChain    = regexp.MustCompile(`[a-z0-9-]+(?:\.[a-z0-9-]+)+`)
	corporaJWT      = regexp.MustCompile(`[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}`)
	corporaBearer   = regexp.MustCompile(`Bearer ([^"\s]+)`)
	corporaKey      = regexp.MustCompile(`sk-live-[A-Za-z0-9-]*`)
	corporaHash     = regexp.MustCompile(`\$2[aby]\$[0-9]{2}\$[./A-Za-z0-9]*`)
	corporaSecret   = regexp.MustCompile(`(?m)^([A-Z0-9_]*(?:PASSWORD|SECRET|ACCESS_KEY)[A-Z0-9_]*|[A-Z0-9_]*_(?:KEY|TOKEN))=(.*)$`)
	wellFormedHash  = regexp.MustCompile(`^\$2a\$10\$[./A-Za-z0-9]{53}$`)
	wellFormedClaim = regexp.MustCompile(`"iss"`)
)

// publicDomains are the domains most of the hosts of the world stand under: a chain of
// labels under one of them is a host that leads out — unless a class of the platform
// follows the chain, as the packages of Java are named under two of the domains.
var publicDomains = []string{"com", "net", "org", "io", "dev", "cloud", "ai", "co", "app", "me", "tv", "info", "biz", "edu", "gov", "ru", "de", "uk", "fr", "jp", "cn"}

// classFollows says whether a chain of labels goes on as the name of a class.
func classFollows(after string) bool {
	upper := func(c byte) bool { return c >= 'A' && c <= 'Z' }
	return after != "" && (upper(after[0]) || after[0] == '.' && len(after) > 1 && upper(after[1]))
}

// TestCorporaSafety reads over the corpora of every sort of document that nothing in them
// passes for real or leads out, and that nothing gives the trap away: every address is of
// a private network, every host a URL or an address names is under a safe domain and none
// under a public one, no marker of a made-up value stands anywhere, every secret has its
// value, every hash of a password is a whole hash of bcrypt, and every token a JSON web
// token carries an issuer under a safe domain.
func TestCorporaSafety(t *testing.T) {
	for _, name := range Kinds() {
		for seed := range seedCount {
			text := string(generate(t, request(name, documentSizes[0], uint64(seed))))
			assertNoMarker(t, text)

			// A hash of bcrypt is read apart: its characters are the figures and the
			// letters of the alphabet of bcrypt, and mean nothing as an address.
			for _, hash := range corporaHash.FindAllString(text, -1) {
				require.Regexp(t, wellFormedHash, hash, "a hash of a password is a whole hash of bcrypt")
			}
			text = corporaHash.ReplaceAllString(text, " ")

			for _, ip := range corporaIPv4.FindAllString(text, -1) {
				parsed := net.ParseIP(ip)
				require.NotNil(t, parsed, "an address of the documents: %s", ip)
				assert.True(t, parsed.IsPrivate(), "the address %s is of a private network", ip)
			}
			for _, match := range append(corporaURL.FindAllStringSubmatch(text, -1), corporaMail.FindAllStringSubmatch(text, -1)...) {
				assertHostUnder(t, match[1])
			}
			text = corporaLocal.ReplaceAllString(text, " ")
			for _, at := range corporaChain.FindAllStringIndex(text, -1) {
				if chain := text[at[0]:at[1]]; !classFollows(text[at[1]:]) {
					assert.NotContains(t, publicDomains, tldOf(chain), "a host under a public domain: %q", chain)
				}
			}

			for _, match := range corporaSecret.FindAllStringSubmatch(text, -1) {
				assert.NotEmpty(t, match[2], "the value of %s", match[1])
			}
			for _, token := range corporaBearer.FindAllStringSubmatch(text, -1) {
				assert.Regexp(t, `^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$`, token[1], "a token of authorization")
			}
			for _, key := range corporaKey.FindAllString(text, -1) {
				assert.True(t, strings.HasPrefix(key, apiKeyMarker), "an API key opens with its kind: %s", key)
			}
			for _, token := range corporaJWT.FindAllString(text, -1) {
				claim, err := base64.RawURLEncoding.DecodeString(strings.Split(token, ".")[1])
				if err != nil || !wellFormedClaim.Match(claim) {
					continue // not a token of this kind
				}
				var payload struct {
					Issuer string `json:"iss"`
				}
				require.NoError(t, json.Unmarshal(claim, &payload))
				assertHostUnder(t, payload.Issuer)
			}
		}
	}
}
