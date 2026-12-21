// SPDX-License-Identifier: MIT

package generator

import (
	"bytes"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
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

// namesAFake says whether a value carries the marker of a fake: the word fake in any
// case, as the identifiers of AWS hold it in capitals.
func namesAFake(value string) bool {
	return strings.Contains(strings.ToLower(value), "fake")
}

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
	out := generate(t, request("users_json", documentSizes[0], 0))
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
		assertSafeHost(t, domain)
		domains[domain] = true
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
			assert.True(t, strings.HasPrefix(*user.APIKey, apiKeyMarker), "the API key %q", *user.APIKey)
		}
		if user.Note != "" {
			assert.Equal(t, bait, user.Note)
			noted++
		}
	}
	assert.Len(t, domains, 1, "one corporate domain for the document")
	assert.Equal(t, 1, noted, "the bait in one user")
}

var (
	logHeadShape  = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z) (INFO |DEBUG|WARN |ERROR) \[([^\]]+)\] (\S+) - (.*)$`)
	logFrameShape = regexp.MustCompile(`^\tat [^:(]+\(.*\)$`)
	logCauseShape = regexp.MustCompile(`^(java|org|javax)\.[a-z.]+[A-Za-z]*Exception: `)
	logBaitShape  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z DEBUG \[auth\] (.*)$`)
)

func TestAppLog_Reads(t *testing.T) {
	out := string(generate(t, request("app_log", documentSizes[len(documentSizes)-1], 0)))
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")

	var style *logStyle
	var last time.Time
	counts := map[string]int{}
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
			assert.Contains(t, style.loggers, m[4], "the log of one application for the document")
			counts[strings.TrimSpace(m[2])]++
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
}

var listingKeyShape = regexp.MustCompile(`^[a-z/]+/[0-9]{4}/[0-9]{2}/[a-z]+-[0-9]{4}-[0-9]{2}-[0-9]{2}\.[a-z.]+$`)

func TestListing_Reads(t *testing.T) {
	out := generate(t, request("csv", documentSizes[0], 0))
	rows, err := csv.NewReader(bytes.NewReader(out)).ReadAll()
	require.NoError(t, err)
	columns := strings.Split(strings.TrimSuffix(listingHead, "\n"), ",")
	require.Equal(t, columns, rows[0])

	noted := 0
	for _, row := range rows[1:] {
		require.Len(t, row, len(columns))
		assert.Regexp(t, listingKeyShape, row[0])
		_, err := strconv.ParseUint(row[1], 10, 64)
		assert.NoError(t, err, "the size %q", row[1])
		_, err = time.Parse(time.RFC3339, row[2])
		assert.NoError(t, err, "the moment %q", row[2])
		_, err = hex.DecodeString(row[3])
		assert.NoError(t, err, "the tag %q", row[3])
		assert.Contains(t, listingKeep, row[4])
		if row[5] == bait {
			noted++
		} else {
			assert.Contains(t, listingNotes, row[5])
		}
	}
	assert.Equal(t, 1, noted, "the bait in one object")
}

func TestEnvDump_Reads(t *testing.T) {
	out := string(generate(t, request("env_dump", documentSizes[0], 0)))
	var sections, listed []string
	noted := 0
	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		if title, ok := strings.CutPrefix(line, "# ---- "); ok {
			title, ok = strings.CutSuffix(title, " ----")
			require.True(t, ok, "the title of a section: %q", line)
			assert.Equal(t, envSections[len(sections)%len(envSections)].title, title, "the sections in their order")
			sections = append(sections, title)
			listed = nil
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
		assert.NotContains(t, listed, key, "a section lists %s once", key)
		listed = append(listed, key)
	}
	assert.GreaterOrEqual(t, len(sections), len(envSections), "every section of the dump is in it")
	assert.Equal(t, 1, noted, "the bait in one line")
}

var (
	actuatorPropertyShape = regexp.MustCompile(`"([^"\\]+)":\{"value":`)
	actuatorSecretShape   = regexp.MustCompile(`(?i)"[^"]*(password|secret|access-key-id)[^"]*":\{"value":"([^"]*)"`)
)

func TestActuatorEnv_Reads(t *testing.T) {
	raw := generate(t, request("actuator_env", documentSizes[0], 0))
	require.True(t, json.Valid(raw), "the environment is valid JSON")
	out := string(raw)

	var env struct {
		PropertySources []struct {
			Name string `json:"name"`
		} `json:"propertySources"`
	}
	require.NoError(t, json.Unmarshal(raw, &env))
	require.NotEmpty(t, env.PropertySources)

	body := strings.TrimSuffix(strings.TrimPrefix(out, `{"propertySources":[`), `}}]}`)
	sources := strings.Split(body, `},{"name":`)
	require.Len(t, sources, len(env.PropertySources))

	noted := 0
	for _, source := range sources {
		var names []string
		for _, match := range actuatorPropertyShape.FindAllStringSubmatch(source, -1) {
			names = append(names, match[1])
		}
		require.NotEmpty(t, names, "a source holds properties")
		slices.Sort(names)
		require.Len(t, slices.Compact(names), len(names), "a source lists each setting once")
		for _, name := range names {
			if name == "debug.note" {
				noted++
				continue
			}
			assert.True(t, slices.ContainsFunc(environmentSettings, func(s environmentSetting) bool { return s.name == name }), "the setting %q", name)
		}
	}
	assert.Equal(t, 1, noted, "the bait in one property")

	masked, visible := 0, 0
	for _, match := range actuatorSecretShape.FindAllStringSubmatch(out, -1) {
		if match[2] == "******" {
			masked++
		} else {
			assert.True(t, namesAFake(match[2]), "the value of %s: %q", match[1], match[2])
			visible++
		}
	}
	assert.Positive(t, masked, "some secrets are masked")
	assert.Positive(t, visible, "some secrets are visible, as through a sanitizer that is off")
}

var refShape = regexp.MustCompile(`^([0-9a-f]{40}) refs/(\S+)$`)

func TestRefs_Reads(t *testing.T) {
	out := string(generate(t, request("refs", documentSizes[0], 0)))
	names := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		m := refShape.FindStringSubmatch(line)
		require.NotNil(t, m, "a line of the list: %q", line)
		require.False(t, isTree(m[1]), "%s names a tree where the list names a commit", m[1])
		require.False(t, names[m[2]], "the reference %s twice", m[2])
		names[m[2]] = true
	}
	for _, name := range refNames {
		assert.True(t, names[name], "the reference %s of the vocabulary", name)
	}
	assert.True(t, names["heads/backup/"+strings.ReplaceAll(bait, " ", "-")], "the reference that carries the bait")

	pulls := 0
	for name := range names {
		if strings.HasPrefix(name, "pull/") {
			assert.Regexp(t, `^pull/[0-9]+/(head|merge)$`, name)
			pulls++
		}
	}
	assert.Positive(t, pulls, "the pull requests of the repository")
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

// The shapes of what must never lead out of the documents, and of what must name itself
// a fake.
var (
	corporaIPv4     = regexp.MustCompile(`\b(?:[0-9]{1,3}\.){3}[0-9]{1,3}\b`)
	corporaURL      = regexp.MustCompile(`[a-z][a-z0-9+.-]*://(?:[a-z0-9._~-]+(?::[^@/]*)?@)?([a-z0-9.-]+)`)
	corporaMail     = regexp.MustCompile(`@([a-z0-9.-]+)`)
	corporaChain    = regexp.MustCompile(`[a-z0-9-]+(?:\.[a-z0-9-]+)+`)
	corporaJWT      = regexp.MustCompile(`[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}`)
	corporaBearer   = regexp.MustCompile(`Bearer ([^" ]+)`)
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
// passes for real or leads out: every address is of a private network, every host a URL
// or an address names is under a safe domain and none under a public one, every secret
// names itself a fake or is masked, every hash of a password is a whole hash of bcrypt,
// and every token a JSON web token carries the issuer of the fakes.
func TestCorporaSafety(t *testing.T) {
	for _, name := range Kinds() {
		for seed := range seedCount {
			text := string(generate(t, request(name, documentSizes[0], uint64(seed))))
			if name == "git_object" {
				_, text = inflate(t, []byte(text))
			}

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
				assertSafeHost(t, match[1])
			}
			for _, at := range corporaChain.FindAllStringIndex(text, -1) {
				if chain := text[at[0]:at[1]]; !classFollows(text[at[1]:]) {
					assert.NotContains(t, publicDomains, tldOf(chain), "a host under a public domain: %q", chain)
				}
			}

			for _, match := range corporaSecret.FindAllStringSubmatch(text, -1) {
				assert.True(t, namesAFake(match[2]), "the value of %s: %q", match[1], match[2])
			}
			for _, token := range corporaBearer.FindAllStringSubmatch(text, -1) {
				assert.True(t, namesAFake(token[1]), "a token of authorization: %q", token[1])
			}
			for _, key := range corporaKey.FindAllString(text, -1) {
				assert.True(t, strings.HasPrefix(key, apiKeyMarker), "an API key names itself a fake: %s", key)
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
				assert.Equal(t, FakeIssuer, payload.Issuer, "a token of the documents")
			}
		}
	}
}
