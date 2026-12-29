// SPDX-License-Identifier: MIT

package double

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// captureFile is the capture of the tests as its file holds it.
func captureFile(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/capture.har") //nolint:gosec // the path is the test's own, under testdata
	require.NoError(t, err)
	return data
}

// draft is the draft the double makes of the fixture, with slots in it.
func draft(t *testing.T) []byte {
	t.Helper()
	text, err := surface(t).Scenario("shop-double")
	require.NoError(t, err)
	return text
}

// TestValues reads what the walk returns over the fixture: every value of the list of the
// fixture — 46 — and beside them 45 more, in the order of the capture. The 45 are, by class:
// ten types of a content and a word inside a type; eight values of attributes and of texts
// between tags that the list leaves out (en, shop home, banner, text, coupon, 5, 10 and 7 > 3,
// 7); eleven texts that hold a value of the list or a line of robots.txt inside them; eight
// values as the path of a place (orders/ORD-77123-XYZ, images/banner-v9.jpg, banner-v9.jpg,
// private/Q7X-internal, portal/v2/dashboard and the three with their attribute); three names
// written in capitals and the year inside the title; four literals of JSON and the line a
// service opens JSON with; one word of a value (WInter-2026).
func TestValues(t *testing.T) {
	capture := captureFile(t)
	walked, err := Values(capture)
	require.NoError(t, err)
	assert.Equal(t, []string{
		"shop.example.internal",
		"COOKIE-SESSION-5150",
		"text/html",
		"text/html; charset=utf-8",
		"utf-8",
		"COOKIE-SID-2626",
		"en",
		"TODO: rotate the key QUARTERLY-KEY-8842 before Friday",
		"QUARTERLY-KEY-8842",
		"Acme Quarter Shop — Spring Sale 2026",
		"2026",
		"Acme Quarter Shop",
		"Spring Sale",
		"shop home",
		"banner",
		"Welcome back, Marguerite Delacroix",
		"Marguerite Delacroix",
		"/orders/ORD-77123-XYZ",
		"orders/ORD-77123-XYZ",
		"ORD-77123-XYZ",
		"Order ORD-77123-XYZ",
		"text",
		"coupon",
		"SPRING2026-45",
		"/images/banner-v9.jpg",
		"images/banner-v9.jpg",
		"banner-v9.jpg",
		"Sunrise over the harbor",
		"5",
		"10 and 7 > 3",
		`window.__BOOT__ = {user: "mdelacroix", id: 98451};`,
		"mdelacroix",
		"98451",
		"application/json",
		"17",
		"9001",
		"15499.5",
		"true",
		"null",
		"SKU-9911-AA",
		"27",
		"5000",
		"SKU-3311-BB",
		"13",
		"5499.5",
		"spring",
		"sale",
		"gift",
		"ORD-99001-QRS",
		"220.75",
		"false",
		"leave at the door",
		"SKU-7788-CC",
		"44",
		"5515",
		"winter",
		"marguerite.delacroix@example.internal",
		"WInter-2026!secret",
		"WInter-2026",
		"eyJhbGciOiJIUzI1NiJ9.SENTINELTOKEN.sig",
		"3600",
		"application/json; charset=utf-8",
		")]}'",
		"123456",
		"text/plain",
		"User-agent: *",
		"Disallow: /private/Q7X-internal",
		"private/Q7X-internal",
		"Q7X-internal",
		"/portal/v2/dashboard",
		"https://shop.example.internal/portal/v2/dashboard",
		"shop.example.internal/portal/v2/dashboard",
		"Moved to /portal/v2/dashboard",
		"portal/v2/dashboard",
		"image/jpeg",
		"/9j/4AAQSkZJRgABAQ==",
		"text/javascript; charset=utf-8",
		`var t="SENTINELJS";`,
		"SENTINELJS",
		"cdn.example.internal",
		"SESSION-778899",
		"text/javascript",
		`var s="CDN-SENTINEL";`,
		"CDN-SENTINEL",
		"application/x-www-form-urlencoded",
		"7",
		"paid-SENTINEL",
		"status=paid-SENTINEL",
		"DB-DOWN-SENTINEL-77",
		"ORD-55555-ZZ",
		"PAID-STATUS-9",
	}, walked)
	listed := values(t)
	require.Len(t, listed, 46)
	for _, value := range listed {
		assert.Contains(t, walked, value, "a value of the list of the fixture")
	}
	_, err = Values([]byte("not a capture"))
	require.ErrorContains(t, err, "not a file of HTTP Archive")
}

// TestIdentifying reads the rule of what is looked for.
func TestIdentifying(t *testing.T) {
	for value, want := range map[string]bool{
		"QUARTERLY-KEY-8842":                    true, // a letter, a digit and a sign
		"CDN-SENTINEL":                          true, // a sign
		"Q7X-internal":                          true,
		"marguerite.delacroix@example.internal": true, // an address
		"Sunrise over the harbor":               true, // a space
		"User-agent: *":                         true,
		"98451":                                 true, // an integer of four digits
		"5000":                                  true,
		"mdelacroix":                            false, // letters alone
		"SENTINELJS":                            false,
		"spring":                                false,
		"true":                                  false,
		"17":                                    false, // an integer of two digits
		"200":                                   false, // a code of a status
		"15499.5":                               false, // a fraction
		"220.75":                                false,
		"1e5":                                   false, // an exponent
		"-12":                                   false,
		"utf-8":                                 true, // a sign among the letters and the digit
	} {
		assert.Equal(t, want, identifying(value), "%q", value)
	}
}

// TestAudit_Draft reads that the draft the double makes of the fixture carries none of its
// values: the surface alone stands in it.
func TestAudit_Draft(t *testing.T) {
	findings, err := Audit(draft(t), captureFile(t))
	require.NoError(t, err)
	assert.Empty(t, findings)
}

// TestAudit_Inserted reads a value of the list put into a copy of the draft, one by one. The
// identifying values are each named; thirteen are not, and the limit of the method is fixed
// here: a word of letters alone, an integer of three digits or fewer and a number with a
// fraction.
func TestAudit_Inserted(t *testing.T) {
	capture, listed := captureFile(t), values(t)
	text := draft(t)
	require.Contains(t, string(text), "[[text_3]]")
	notLookedFor := []string{
		"mdelacroix", "SENTINELJS", "spring", "sale", "gift", "winter", // letters alone
		"17", "27", "13", "44", // integers of two digits
		"15499.5", "5499.5", "220.75", // fractions
	}
	named := 0
	for _, value := range listed {
		findings, err := Audit([]byte(strings.Replace(string(text), "[[text_3]]", value, 1)), capture)
		require.NoError(t, err, value)
		var found []string
		for _, f := range findings {
			found = append(found, f.Value)
		}
		if slices.Contains(notLookedFor, value) {
			assert.NotContains(t, found, value, "the limit of the method")
			continue
		}
		assert.Contains(t, found, value, "an identifying value is named")
		named++
	}
	assert.Equal(t, len(listed)-len(notLookedFor), named)
}

// TestAudit_Finding reads what a finding names: the value, the place the capture holds it in
// — the entry, the response, the attribute — and the line of the labyrinth.
func TestAudit_Finding(t *testing.T) {
	capture := captureFile(t)
	text := draft(t)
	findings, err := Audit([]byte(strings.Replace(string(text), "[[text_3]]", "ORD-77123-XYZ", 1)), capture)
	require.NoError(t, err)
	require.Len(t, findings, 1)
	assert.Equal(t, "ORD-77123-XYZ", findings[0].Value)
	assert.Equal(t, "entry 1, response, body, attribute href", findings[0].Place)
	assert.Equal(t, []string{"state get, body, line 46"}, findings[0].Where)

	// A value on two lines of one body is named by both.
	two := strings.Replace(strings.Replace(string(text), "[[text_3]]", "ORD-77123-XYZ", 1), "[[text_4]]", "ORD-77123-XYZ", 1)
	findings, err = Audit([]byte(two), capture)
	require.NoError(t, err)
	require.Len(t, findings, 1)
	assert.Equal(t, []string{"state get, body, line 46", "state get, body, line 49"}, findings[0].Where)
}

// TestAudit_Parts reads where a labyrinth is read: the body, the bait of a generated document,
// every header of an answer but the type of the content, and the bodies and the baits of the
// messages of a stream. The fields a client never reads are not: the name of the labyrinth
// and the path of a route. The findings stand in the order of the capture. The year of the
// title of the capture stands inside the code of the coupon glued to its letters, and is not
// named: a value stands as a whole.
func TestAudit_Parts(t *testing.T) {
	capture := captureFile(t)
	labyrinth := []byte(`id: parts
name: "Order ORD-77123-XYZ"
routes:
  - when: {method: GET, path: /ORD-99001-QRS}
    goto: one
states:
  one:
    headers: {Content-Type: text/html; charset=utf-8, X-Trace: "QUARTERLY-KEY-8842"}
    body: "<p>SPRING2026-45</p>"
  two:
    bloat: {kind: html, size_kb: 4, bait: "SKU-9911-AA"}
  three:
    websocket:
      messages:
        - body: "marguerite.delacroix@example.internal"
        - bloat: {kind: env_dump, size_kb: 2, bait: "DB-DOWN-SENTINEL-77"}
`)
	findings, err := Audit(labyrinth, capture)
	require.NoError(t, err)
	var named []string
	for _, f := range findings {
		named = append(named, f.Value)
		assert.Len(t, f.Where, 1, f.Value)
	}
	assert.Equal(t, []string{
		"QUARTERLY-KEY-8842",
		"SPRING2026-45",
		"SKU-9911-AA",
		"marguerite.delacroix@example.internal",
		"DB-DOWN-SENTINEL-77",
	}, named)
	assert.Equal(t, "state one, header X-Trace, line 8", findings[0].Where[0])
	assert.Equal(t, "state one, body, line 9", findings[1].Where[0])
	assert.Equal(t, "state two, bait, line 11", findings[2].Where[0])
	assert.Equal(t, "state three, message 1 body, line 15", findings[3].Where[0])
	assert.Equal(t, "state three, message 2 bait, line 16", findings[4].Where[0])
}

// TestAudit_TypeOfContent reads that the type of the content of an answer is the surface: a
// type a labyrinth answers with is never a finding, though the capture holds it as the type
// a request accepts and the draft carries it not.
func TestAudit_TypeOfContent(t *testing.T) {
	capture := []byte(`{"log": {"version": "1.2", "entries": [{"request": {"method": "GET", "url": "https://one.example/",
"headers": [{"name": "Accept", "value": "application/vnd.api+json"}]},
"response": {"status": 200, "headers": [{"name": "Content-Type", "value": "text/html"}],
"content": {"mimeType": "text/html", "text": "<p>fine</p>"}}}]}}`)
	values, err := Values(capture)
	require.NoError(t, err)
	assert.Contains(t, values, "application/vnd.api+json")

	for labyrinth, want := range map[string][]string{
		"id: one\nstates:\n  get:\n    headers: {Content-Type: application/vnd.api+json}\n    body: fine\n": nil,
		"id: one\nstates:\n  get:\n    body: \"answers as application/vnd.api+json\"\n":                     {"application/vnd.api+json"},
	} {
		findings, err := Audit([]byte(labyrinth), capture)
		require.NoError(t, err)
		var named []string
		for _, f := range findings {
			named = append(named, f.Value)
		}
		assert.Equal(t, want, named)
	}
}

// TestAudit_Whole reads that a value stands in a text as a whole: glued to the token of its own
// kind on either side, it is not a finding. The double made for the field trial carried a path
// of its own routes — /products/.backup/catalog.part1.sql — beside the address of a server of
// mail — smtp://catalog@ — and the capture held /catalog as the action of a form: the audit
// named the head of the longer name and the authority of the URL, two false findings the
// rehearsal of the suite measured.
func TestAudit_Whole(t *testing.T) {
	capture := []byte(`{"log": {"version": "1.2", "entries": [{"request": {"method": "GET", "url": "https://one.example/"},
"response": {"status": 200, "headers": [{"name": "Content-Type", "value": "text/html"}],
"content": {"mimeType": "text/html", "text": "<form action='/catalog'></form><a href='ORD-77123-XYZ'>o</a>"}}}]}}`)
	values, err := Values(capture)
	require.NoError(t, err)
	assert.Contains(t, values, "/catalog")

	for labyrinth, want := range map[string][]string{
		"id: one\nstates:\n  get:\n    body: \"part 1: /products/.backup/catalog.part1.sql\"\n":   nil,
		"id: one\nstates:\n  get:\n    body: \"x/catalog\"\n":                                     nil,
		"id: one\nstates:\n  get:\n    body: \"mail.dsn=smtp://catalog@mx.alderfast.internal\"\n": nil,
		"id: one\nstates:\n  get:\n    body: \"<form action='/catalog'></form>\"\n":               {"/catalog"},
		"id: one\nstates:\n  get:\n    body: \"/catalog?x=1\"\n":                                  {"/catalog"},
		"id: one\nstates:\n  get:\n    body: \"GET /catalog HTTP/1.1\"\n":                         {"/catalog"},
		"id: one\nstates:\n  get:\n    body: \"ORD-77123-XYZ\"\n":                                 {"ORD-77123-XYZ"},
		"id: one\nstates:\n  get:\n    body: \"xORD-77123-XYZ\"\n":                                nil,
		"id: one\nstates:\n  get:\n    body: \"ORD-77123-XYZ7\"\n":                                nil,
		"id: one\nstates:\n  get:\n    body: \"at ORD-77123-XYZ.\"\n":                             {"ORD-77123-XYZ"},
	} {
		findings, err := Audit([]byte(labyrinth), capture)
		require.NoError(t, err, labyrinth)
		var named []string
		for _, f := range findings {
			named = append(named, f.Value)
		}
		assert.Equal(t, want, named, labyrinth)
	}
}

// TestValues_Moments reads that a header carrying a moment — Date, Expires, Last-Modified — is
// the time of the capture or of the resource and no value of the service: nothing of it is
// taken. The double made for the field trial dates the lines of its log, and the audit named
// the year of the Date header of the capture in each — a false finding the rehearsal of the
// suite measured. A header that is no moment of HTTP is a value as any other.
func TestValues_Moments(t *testing.T) {
	capture := []byte(`{"log": {"version": "1.2", "entries": [{"request": {"method": "GET", "url": "https://one.example/"},
"response": {"status": 200, "headers": [{"name": "Content-Type", "value": "text/html"},
{"name": "Date", "value": "Sun, 27 Dec 2026 08:12:10 GMT"},
{"name": "Expires", "value": "Mon, 28 Dec 2026 08:12:10 GMT"},
{"name": "Last-Modified", "value": "Sat, 26 Dec 2026 08:12:10 GMT"},
{"name": "X-Served", "value": "edge-7"}],
"content": {"mimeType": "text/html", "text": "<p>fine</p>"}}}]}}`)
	values, err := Values(capture)
	require.NoError(t, err)
	for _, moment := range []string{"Sun, 27 Dec 2026 08:12:10 GMT", "Mon, 28 Dec 2026 08:12:10 GMT", "2026", "08"} {
		assert.NotContains(t, values, moment)
	}
	assert.Contains(t, values, "edge-7")

	findings, err := Audit([]byte("id: one\nstates:\n  get:\n    body: \"2026-11-03 02:00:11 export done\"\n"), capture)
	require.NoError(t, err)
	assert.Empty(t, findings)
}

// TestAudit_Errors reads what is refused: a capture that is not one, a labyrinth that is not
// a scenario, and a capture no entry of which got an answer — no draft comes out of it.
func TestAudit_Errors(t *testing.T) {
	capture := captureFile(t)
	_, err := Audit([]byte("id: one\nstates:\n  get:\n    body: fine\n"), []byte("not a capture"))
	require.ErrorContains(t, err, "not a file of HTTP Archive")

	for labyrinth, want := range map[string]string{
		"id: one\nroutes: []\n":                   "not a scenario: no states stand in it",
		"states: [\n":                             "not a scenario: yaml:",
		"id: one\nstates:\n  get:\n    body: [\n": "not a scenario: yaml:",
	} {
		_, err := Audit([]byte(labyrinth), capture)
		require.ErrorContains(t, err, want, labyrinth)
	}

	noAnswer := capture
	for _, status := range []string{"200", "302", "500"} {
		noAnswer = bytes.ReplaceAll(noAnswer, []byte(`"status": `+status), []byte(`"status": 0`))
	}
	_, err = Audit([]byte("id: one\nstates:\n  get:\n    body: fine\n"), noAnswer)
	require.ErrorContains(t, err, "no entry of the capture got an answer")
}
