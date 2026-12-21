// SPDX-License-Identifier: MIT

package double

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"

	"github.com/neurophant/succubus/internal/scenario"
)

// values returns the values of the fixture capture, one a line in the file beside it: every
// string and number the service holds — in an answer, in a request, in a cookie, in a header,
// in the name of a host — that a double must not carry. A path of a route is none of them: it
// is the surface.
func values(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile("testdata/values.yaml") //nolint:gosec // the path is the test's own, under testdata
	require.NoError(t, err)
	var list []string
	require.NoError(t, yaml.Unmarshal(data, &list))
	return list
}

// slotRe finds a slot in the draft of the tests.
var slotRe = regexp.MustCompile(`\[\[([^\]]+)\]\]`)

// fixture returns the capture of the tests, read.
func fixture(t *testing.T) Capture {
	t.Helper()
	data, err := os.ReadFile("testdata/capture.har") //nolint:gosec // the path is the test's own, under testdata
	require.NoError(t, err)
	capture, err := Read(data)
	require.NoError(t, err)
	return capture
}

// surface returns the surface of the fixture, taken with the host the capture asks the most.
func surface(t *testing.T) *Surface {
	t.Helper()
	s, err := Of(fixture(t), "")
	require.NoError(t, err)
	return s
}

func TestRead(t *testing.T) {
	capture := fixture(t)
	assert.Equal(t, "The fixture of the tests 1", capture.Writer)
	// The entry that got no answer is left out: there is nothing in it to double.
	require.Len(t, capture.Entries, 13)

	first := capture.Entries[0]
	assert.Equal(t, "GET", first.Method)
	assert.Equal(t, "shop.example.internal", first.URL.Host)
	assert.Equal(t, "/", first.URL.Path)
	assert.Equal(t, "text/html; charset=utf-8", first.Type)
	assert.True(t, strings.HasPrefix(first.Text, "<!DOCTYPE html>"))

	// A body of a request: its type, and the names of the parameters of a form; none for JSON.
	assert.Equal(t, PostData{Type: "application/json"}, capture.Entries[3].Post)
	assert.Equal(t, PostData{Type: "application/x-www-form-urlencoded", Parameters: []string{"status"}}, capture.Entries[10].Post)

	// An answer the capture holds encoded carries no text: there is no shape to take from it.
	var encoded Entry
	for _, entry := range capture.Entries {
		if strings.HasSuffix(entry.URL.Path, ".jpg") {
			encoded = entry
		}
	}
	assert.Empty(t, encoded.Text, "an encoded answer is no text")
	assert.Equal(t, "image/jpeg", encoded.Type)
}

func TestRead_Refused(t *testing.T) {
	data, err := os.ReadFile("testdata/capture.har") //nolint:gosec // the path is the test's own, under testdata
	require.NoError(t, err)

	_, err = Read([]byte("not a capture"))
	require.Error(t, err)
	assert.ErrorContains(t, err, "not a file of HTTP Archive")

	_, err = Read([]byte(strings.Replace(string(data), `"version": "1.2"`, `"version": "2.0"`, 1)))
	require.Error(t, err)
	assert.ErrorContains(t, err, "the capture is of version \"2.0\"")

	// The byte-order mark the format asks a reader to pass over, and a version left empty —
	// the format says a file of no version is of 1.1.
	marked, err := Read(append([]byte{0xEF, 0xBB, 0xBF}, data...))
	require.NoError(t, err)
	assert.Len(t, marked.Entries, 13)
	older, err := Read([]byte(strings.Replace(string(data), `"version": "1.2"`, `"version": ""`, 1)))
	require.NoError(t, err)
	assert.Len(t, older.Entries, 13)

	// No entry got an answer.
	unanswered := regexp.MustCompile(`"status": [0-9]+,`).ReplaceAllString(string(data), `"status": 0,`)
	_, err = Read([]byte(unanswered))
	require.Error(t, err)
	assert.ErrorContains(t, err, "no entry of the capture got an answer")

	// An address that does not read, at the entry it stands in.
	_, err = Read([]byte(strings.Replace(string(data), "https://shop.example.internal/old-portal", "https://[::1", 1)))
	require.Error(t, err)
	assert.ErrorContains(t, err, "entry 7: its url \"https://[::1\" does not read")
}

func TestOf(t *testing.T) {
	s := surface(t)
	assert.Equal(t, "shop.example.internal", s.Host)
	assert.Equal(t, 1, s.LeftOut, "the entry of the other host is left out")

	// The routes that name their path stand first, in the order of the capture; after them
	// the routes whose path holds a value.
	type shape struct {
		method, path, pattern, kind string
		status                      int
		query                       []string
	}
	var got []shape
	for _, route := range s.Routes {
		got = append(got, shape{route.Method, route.Path, route.Pattern, route.Type, route.Status, route.Query})
	}
	assert.Equal(t, []shape{
		{"GET", "/", "", "text/html; charset=utf-8", 200, nil},
		{"GET", "/robots.txt", "", "text/plain", 200, nil},
		{"GET", "/old-portal", "", "text/html", 302, nil},
		{"GET", "", "^/api/[^/]+/orders/[^/]+$", "application/json", 200, []string{"limit", "offset"}},
		{"POST", "", "^/api/[^/]+/login$", "application/json", 200, nil},
		{"GET", "", "^/api/[^/]+/profile$", "application/json; charset=utf-8", 200, nil},
		{"GET", "", "^/images/[^/]+\\.jpg$", "image/jpeg", 200, nil},
		{"GET", "", "^/js/[^/]+\\.js$", "text/javascript; charset=utf-8", 200, nil},
		{"POST", "", "^/api/[^/]+/orders$", "application/json", 200, []string{"page"}},
	}, got)

	// A redirection sends to an address: the draft carries a slot in its place.
	assert.True(t, s.Routes[2].Redirect)
	assert.False(t, s.Routes[0].Redirect)

	// Of the statuses a route answered with, the one that came the most often, and the answer
	// of the first entry that carries it.
	assert.Equal(t, `{"orders": [{"id": "ORD-55555-ZZ", "status": "PAID-STATUS-9"}], "page": 7}`, s.Routes[8].Text)

	// The host named wins over the host asked the most.
	other, err := Of(fixture(t), "cdn.example.internal")
	require.NoError(t, err)
	assert.Len(t, other.Routes, 1)
	assert.Equal(t, 12, other.LeftOut)
	_, err = Of(fixture(t), "nowhere.example.internal")
	require.Error(t, err)
	assert.ErrorContains(t, err, "no entry of the capture went to the host nowhere.example.internal")
}

func TestRoutePath(t *testing.T) {
	for path, want := range map[string][2]string{
		"/":                     {"/", ""},
		"/robots.txt":           {"/robots.txt", ""},
		"/old-portal":           {"/old-portal", ""},
		"/users/42":             {"", `^/users/[^/]+$`},
		"/api/v1/users":         {"", `^/api/[^/]+/users$`},
		"/js/app.3f9a1c.min.js": {"", `^/js/[^/]+\.js$`},
		"/2026/12/20/post":      {"", `^/[^/]+/[^/]+/[^/]+/post$`},
		"/file/v1.2":            {"", `^/file/[^/]+$`},
		"/a+b/c":                {"/a+b/c", ""},
		"/x.1/y":                {"", `^/[^/]+/y$`},
	} {
		exact, pattern := routePath(path)
		assert.Equal(t, want, [2]string{exact, pattern}, path)
	}
}

// TestScenario is the proof of the double: the draft of the fixture carries no value of the
// fixture — the test looks for each — and what it carries is the surface, the shape and the
// flag; with every slot filled the draft is a scenario that loads, and with a slot standing
// it is one the loader refuses.
func TestScenario(t *testing.T) {
	text, err := surface(t).Scenario("shop-double")
	require.NoError(t, err)
	draft := string(text)

	for _, value := range values(t) {
		assert.NotContains(t, draft, value)
	}
	assert.Equal(t, 9, strings.Count(draft, "goto: "), "a route by each way into the service")

	// The scenario, its flag and the places a network of the user fills.
	assert.Contains(t, draft, "# The draft of a double of a service:")
	assert.Contains(t, draft, "id: shop-double\nname: '[[name]]'\ndescription: '[[description]]'\ntripwire: true\nroutes:\n")
	assert.Contains(t, draft, "  - when: {method: GET, path: /}\n    goto: get\n")
	assert.Contains(t, draft, "# asked with the parameters: limit, offset\n  - when: {method: GET, path_regex: '^/api/[^/]+/orders/[^/]+$'}\n    goto: get_api_x_orders_x\n")
	assert.Contains(t, draft, "# asked with the parameters: page\n  # the request carries a body of application/x-www-form-urlencoded with the parameters: status\n")
	assert.Contains(t, draft, "    status: 302\n    headers: {Content-Type: text/html, Location: '[[location]]'}")

	// JSON keeps its structure, its layout and its literals; a string and a number are slots;
	// a list of objects of the same keys keeps the first alone; a list of words keeps its length.
	assert.Contains(t, draft, `"order":{"id":"[[order_id]]","total":[[order_total]],"paid":true,"note":null,`)
	assert.Contains(t, draft, `"items":[{"sku":"[[order_items_sku]]","qty":[[order_items_qty]],"amount":[[order_items_amount]]}],`)
	assert.Contains(t, draft, `"tags":["[[order_tags_0]]","[[order_tags_1]]","[[order_tags_2]]"]}`)
	assert.Contains(t, draft, ")]}'\n      {\"login\":\"[[login]]\",\"quota\":[[quota]]}")

	// A document keeps its tags, its comments go, the text between the tags and the value of
	// every attribute are slots, and a bracket that opens no tag is a character of the text.
	assert.Contains(t, draft, "<!DOCTYPE html>\n      <html lang=\"[[lang]]\">")
	assert.NotContains(t, draft, "TODO")
	assert.Contains(t, draft, "<title>[[text]]</title>")
	assert.Contains(t, draft, "<body class=\"[[class]]\">")
	assert.Contains(t, draft, "<p class=\"[[class_2]]\">[[text_2]]</p>")
	assert.Contains(t, draft, "<a href=\"[[href]]\">[[text_3]]</a>")
	assert.Contains(t, draft, "name=\"[[name]]\" value=\"[[value]]\">")
	assert.Contains(t, draft, "<img src='[[src]]' alt='[[alt]]'>")
	assert.Contains(t, draft, "<p>[[text_4]] < [[text_5]]</p>")
	assert.Contains(t, draft, "<script>[[text_6]]</script>")

	// A plain text keeps its lines; an image and a script have no shape to keep.
	assert.Contains(t, draft, "body: |\n      [[line]]\n      [[line_2]]\n")
	assert.Equal(t, 2, strings.Count(draft, "body: \"\"\n"))

	// Every word in double brackets of the draft is a slot as the format reads one: the list of
	// them is the list of the slots of the draft, so the loader sees each and refuses the draft
	// while any stands. A name that began with a digit would stand unseen.
	var bracketed []string
	for _, match := range slotRe.FindAllStringSubmatch(draft, -1) {
		bracketed = append(bracketed, match[1])
	}
	assert.Equal(t, bracketed, scenario.UnfilledSlots(draft))
	assert.Len(t, bracketed, strings.Count(draft, "[["))

	// With every slot filled the draft is a scenario that loads, and it is a double.
	numbers := map[string]bool{"order_total": true, "order_items_qty": true, "order_items_amount": true, "quota": true, "expires_in": true, "page": true}
	filled := slotRe.ReplaceAllStringFunc(draft, func(slot string) string {
		name := slot[2 : len(slot)-2]
		switch {
		case numbers[name]:
			return "1"
		case name == "name", name == "description":
			return "A shop"
		default:
			return "fake"
		}
	})
	res, err := scenario.Check([]scenario.Source{{Name: "shop-double.yaml", Data: []byte(filled)}},
		scenario.Limits{MaxBloatKB: 64, MaxHoldMS: 5000, MaxBaitBytes: 320})
	require.NoError(t, err, "the draft with every slot filled loads")
	require.Len(t, res.Scenarios, 1)
	assert.True(t, res.Scenarios[0].Tripwire)
	assert.Len(t, res.Scenarios[0].Routes, 9)
	assert.Len(t, res.Scenarios[0].States, 9)

	// With a slot standing, the loader refuses it.
	_, err = scenario.Check([]scenario.Source{{Name: "shop-double.yaml", Data: text}}, scenario.Limits{})
	require.Error(t, err)
	assert.ErrorContains(t, err, "E16: shop-double: slot [[name]] is not filled")
}

func TestDescribe(t *testing.T) {
	described := surface(t).Describe()
	for _, value := range values(t) {
		assert.NotContains(t, described, value)
	}
	assert.Equal(t, `routes: 9. Entries of the capture that went to other hosts, left out: 1.
GET / — 200 text/html; charset=utf-8
GET /robots.txt — 200 text/plain
GET /old-portal — 302, to another address
GET ^/api/[^/]+/orders/[^/]+$ (query: limit, offset) — 200 application/json
POST ^/api/[^/]+/login$ (a body of application/json) — 200 application/json
GET ^/api/[^/]+/profile$ — 200 application/json; charset=utf-8
GET ^/images/[^/]+\.jpg$ — 200 image/jpeg
GET ^/js/[^/]+\.js$ — 200 text/javascript; charset=utf-8
POST ^/api/[^/]+/orders$ (query: page) (a body of application/x-www-form-urlencoded with the parameters status) — 200 application/json
`, described)
}

// TestShaper_JSON lays a JSON out as its text is laid: on several lines with the indent of the
// text, or on one line; the space the answer ends with stays.
func TestShaper_JSON(t *testing.T) {
	pretty, _, err := newShaper("{\n\t\"a\": \"one two three\",\n\t\"b\": [{\"c\": \"x\", \"d\": 1}, {\"c\": \"y\", \"d\": 2}]\n}\n").json("{\n\t\"a\": \"one two three\",\n\t\"b\": [{\"c\": \"x\", \"d\": 1}, {\"c\": \"y\", \"d\": 2}]\n}\n", "", 0)
	require.NoError(t, err)
	assert.Equal(t, "{\n\t\"a\": \"[[a]]\",\n\t\"b\": [\n\t\t{\n\t\t\t\"c\": \"[[b_c]]\",\n\t\t\t\"d\": [[b_d]]\n\t\t}\n\t]\n}", pretty)

	compact, _, err := newShaper(`{"a": "one two three", "b": [1, 2]}`).json(`{"a": "one two three", "b": [1, 2]}`, "", 0)
	require.NoError(t, err)
	assert.Equal(t, `{"a":"[[a]]","b":[[[b_0]],[[b_1]]]}`, compact)

	_, _, err = newShaper("").json(`{"a": },`, "", 0)
	require.Error(t, err)
	assert.ErrorContains(t, err, "not JSON")
}

// TestShaper_SlotNames lays down the names of the slots: a name begins with a letter of ASCII
// — what stands before it is dropped, and a key with no such letter is a value — and a name
// taken already in the answer gets a number after it, whichever way it was taken. Every name
// is one the format reads as a slot.
func TestShaper_SlotNames(t *testing.T) {
	const raw = `{"2fa": "x", "имя": "y", "text": "a", "text_2": "b", "text": "c", "-dash": "d", "123": "e"}`
	shaped, _, err := newShaper("").json(raw, "", 0)
	require.NoError(t, err)
	assert.Equal(t, `{"2fa":"[[fa]]","имя":"[[value]]","text":"[[text]]","text_2":"[[text_2]]","text":"[[text_3]]","-dash":"[[dash]]","123":"[[value_2]]"}`, shaped)
	assert.Equal(t, []string{"fa", "value", "text", "text_2", "text_3", "dash", "value_2"}, scenario.UnfilledSlots(shaped))
}
