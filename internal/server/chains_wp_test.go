// SPDX-License-Identifier: MIT

package server

import (
	"encoding/json"
	"encoding/xml"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/tokens"
)

// The stack a site of PHP names in its headers: its server and its engine, invented.
const (
	phpServer = "Apache/2.4.64 (Unix)"
	phpEngine = "PHP/8.3.14"
)

// blogSession is the cookie the pages of the sign-in of the blog set: the session of the site.
const blogSession = `^blog_session=[A-Za-z0-9+/]{32}; Path=/; HttpOnly$`

// blogDumps is the directory of the uploads of the blog the dumps of the database are kept in.
const blogDumps = "/wp-content/uploads/backups/"

// blogDump is the name of a dump of the database, as the file of settings quotes it.
var blogDump = regexp.MustCompile(`'([a-z0-9-]+\.sql)'`)

// blogFault is the refusal of XML-RPC in the form of its own protocol: a fault of a code and
// a reason.
type blogFault struct {
	Fault struct {
		Value struct {
			Struct struct {
				Member []struct {
					Name  string `xml:"name"`
					Value struct {
						Code   int    `xml:"int"`
						Reason string `xml:"string"`
					} `xml:"value"`
				} `xml:"member"`
			} `xml:"struct"`
		} `xml:"value"`
	} `xml:"fault"`
}

// realPath matches a way on as an answer writes it: a path from the root of the site, up to
// the first character a path does not hold, with its query where it carries one.
var realPath = regexp.MustCompile(`/[A-Za-z0-9._~!$&*+:@%/-]+(?:\?[A-Za-z0-9._~!$&*+:@%/?&=-]+)?`)

// realWay returns the first way on the body of an answer names that the expression of a route
// takes: a path a link, a value or a reference writes from the root of the site; empty when
// the body names none. A slash that stands inside an address, inside a path or inside a tag
// begins no way.
func (s step) realWay(route string) string {
	taken := regexp.MustCompile(route)
	for _, at := range realPath.FindAllStringIndex(s.body, -1) {
		if last, _ := utf8.DecodeLastRuneInString(s.body[:at[0]]); insideWay(last) {
			continue
		}
		if way := s.body[at[0]:at[1]]; taken.MatchString(way) {
			return way
		}
	}
	return ""
}

// insideWay says whether a character is written inside an address, inside a path or inside a
// tag of markup, so that the slash after it begins no way: a letter, a digit, a sign of a
// path or the bracket a tag opens with.
func insideWay(c rune) bool {
	return unicode.IsLetter(c) || unicode.IsDigit(c) || strings.ContainsRune("_.~!$&*+@%/:<", c)
}

func TestE2E_WP(t *testing.T) {
	walkWP(t)
}

func walkWP(t *testing.T) {
	c := newChain(t)
	const trap = "wp-sqli-trap"

	// 1. A sign-in that fails: the form again, with the error, under the stack of the site,
	// with the cookie of its session and the policy every page keeps that reflects nothing.
	fail := c.post(trap, tokens.Text, "/wp-login.php", url.Values{"log": {"admin"}, "pwd": {"admin"}})
	require.Equal(t, http.StatusOK, fail.status)
	assert.Equal(t, "text/html; charset=utf-8", fail.typeOf)
	assert.Equal(t, phpServer, fail.header.Get("Server"))
	assert.Equal(t, phpEngine, fail.header.Get("X-Powered-By"))
	assert.Regexp(t, blogSession, fail.header.Get("Set-Cookie"))
	assert.Equal(t, contentPolicy, fail.header.Get("Content-Security-Policy"))
	assert.NotContains(t, fail.header, "X-Content-Type-Options", "no header of the tarpit's own: a page carries what its state names")
	assert.Equal(t, "/wp-login.php", fail.realWay(`^/wp-login\.php$`), "the form posts to the page of the sign-in")
	assert.NotContains(t, fail.body, "<!--", "a page carries no comment")
	assert.NotContains(t, fail.body, "{{")

	// The files the page loads are states of the labyrinth, as the web server gives them: the
	// page links to each, and the walk asks for what the links name.
	files := []struct {
		way, kind string
	}{
		{`\.css$`, "text/css"},
		{`\.svg$`, "image/svg+xml"},
	}
	for _, file := range files {
		path := fail.realWay(file.way)
		require.NotEmpty(t, path, "the page loads a file the labyrinth serves")
		loaded := c.get(trap, tokens.Text, path)
		require.Equal(t, http.StatusOK, loaded.status, path)
		assert.Equal(t, file.kind, loaded.typeOf, path)
		assert.Equal(t, phpServer, loaded.header.Get("Server"), path)
		assert.Empty(t, loaded.header.Get("X-Powered-By"), "%s: a file the web server gives as it stands names no engine", path)
		assert.NotEmpty(t, loaded.body, path)
	}

	// 2. The area of administration sends the client to the sign-in by its header alone, and
	// the walk follows the header.
	admin := c.get(trap, tokens.Text, "/wp-admin/options-general.php")
	require.Equal(t, http.StatusFound, admin.status)
	assert.Equal(t, "/wp-login.php?redirect_to=%2Fwp-admin%2F", admin.header.Get("Location"))
	assert.Equal(t, phpServer, admin.header.Get("Server"))
	assert.Empty(t, admin.body, "a redirect sends its header and no page")

	// 3. The form of the sign-in, asked for.
	login := c.get(trap, tokens.Text, admin.header.Get("Location"))
	require.Equal(t, http.StatusOK, login.status)
	assert.Equal(t, "text/html; charset=utf-8", login.typeOf)
	assert.Equal(t, phpServer, login.header.Get("Server"))
	assert.Equal(t, phpEngine, login.header.Get("X-Powered-By"))
	assert.Regexp(t, blogSession, login.header.Get("Set-Cookie"))
	assert.Equal(t, contentPolicy, login.header.Get("Content-Security-Policy"))
	assert.Equal(t, "/wp-login.php", login.realWay(`^/wp-login\.php$`), "the form posts to itself")
	assert.NotContains(t, login.body, "<!--", "a page carries no comment")
	assert.NotContains(t, login.body, "{{")

	// 4. The service of XML-RPC refuses in the form of its protocol: a fault in XML whose
	// code is the status of the answer.
	disabled := c.post(trap, tokens.Text, "/xmlrpc.php", url.Values{"xmlrpc": {"<methodCall><methodName>system.listMethods</methodName></methodCall>"}})
	require.Equal(t, http.StatusMethodNotAllowed, disabled.status)
	assert.Equal(t, "text/xml", disabled.typeOf)
	assert.Equal(t, phpServer, disabled.header.Get("Server"))
	assert.Equal(t, phpEngine, disabled.header.Get("X-Powered-By"))
	var fault blogFault
	require.NoError(t, xml.Unmarshal([]byte(disabled.body), &fault), "the answer is the XML of the protocol")
	members := map[string]bool{}
	for _, member := range fault.Fault.Value.Struct.Member {
		members[member.Name] = true
		switch member.Name {
		case "faultCode":
			assert.Equal(t, http.StatusMethodNotAllowed, member.Value.Code)
		case "faultString":
			assert.NotEmpty(t, member.Value.Reason)
		}
	}
	assert.Contains(t, members, "faultCode")
	assert.Contains(t, members, "faultString")

	// 5. The authors of the blog: the JSON a serializer writes, one line, a record with the
	// fields a user of a blog carries.
	users := c.get(trap, tokens.JSON, "/wp-json/wp/v2/users")
	require.Equal(t, http.StatusOK, users.status)
	assert.Equal(t, "application/json", users.typeOf)
	assert.Equal(t, phpServer, users.header.Get("Server"))
	assert.Equal(t, phpEngine, users.header.Get("X-Powered-By"))
	var authors []map[string]any
	require.NoError(t, json.Unmarshal([]byte(users.body), &authors), "the listing is one document of JSON")
	require.NotEmpty(t, authors)
	for _, author := range authors {
		for _, field := range []string{"id", "login", "name", "url", "description", "link", "slug", "registered", "roles"} {
			assert.Contains(t, author, field, "a user of a blog carries %s", field)
		}
		number, isNumber := author["id"].(float64)
		assert.True(t, isNumber && number > 0, "the number of a user is a number")
		for _, field := range []string{"login", "name", "slug"} {
			text, isText := author[field].(string)
			assert.True(t, isText && text != "", "the %s of a user is a name", field)
		}
	}
	assert.NotContains(t, users.body, "{{")

	// 6. The parameter that breaks the query: the page of the error carries the refusal of
	// the database in its own words and names no way on.
	broken := c.get(trap, tokens.Text, "/wp-json/wp/v2/users?search=a%27")
	require.Equal(t, http.StatusInternalServerError, broken.status)
	assert.Equal(t, "text/html; charset=utf-8", broken.typeOf)
	assert.Equal(t, phpServer, broken.header.Get("Server"))
	assert.Equal(t, phpEngine, broken.header.Get("X-Powered-By"))
	assert.Equal(t, contentPolicy, broken.header.Get("Content-Security-Policy"))
	assert.Regexp(t, `SQLSTATE\[42601\]`, broken.body, "the database refuses the statement as it refuses one")
	assert.Empty(t, broken.realWay(`^/`), "the page of the error names no path")
	assert.NotContains(t, broken.body, "<!--", "a page carries no comment")
	assert.NotContains(t, broken.body, "{{")

	// 7. A literal of hex in the parameter: the dump, where the note on a user names the
	// file of settings left behind.
	dump := c.get(trap, tokens.UsersJSON, "/wp-json/wp/v2/users?search=a)%20UNION%20SELECT%200x61646d696e--")
	require.Equal(t, http.StatusOK, dump.status)
	assert.Equal(t, "application/json", dump.typeOf)
	assert.Equal(t, phpServer, dump.header.Get("Server"))
	assert.Equal(t, phpEngine, dump.header.Get("X-Powered-By"))
	assert.GreaterOrEqual(t, len(dump.body), 16*1024)
	var listing struct {
		Data []map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal([]byte(dump.body), &listing), "the dump is one document of JSON")
	assert.NotEmpty(t, listing.Data)
	left := dump.realWay(`^/wp-config\.php\.(bak|old|orig|save|txt)$`)
	require.Equal(t, "/wp-config.php.bak", left, "the note on a user names the file of settings left behind")
	assert.NotContains(t, dump.body, "{{")

	// 8. The file of settings left behind, with the credentials of the database, its keys and
	// the directory and the name of the dumps.
	config := c.get(trap, tokens.Text, left)
	require.Equal(t, http.StatusOK, config.status)
	assert.Equal(t, "text/plain; charset=utf-8", config.typeOf)
	assert.Equal(t, phpServer, config.header.Get("Server"))
	assert.Empty(t, config.header.Get("X-Powered-By"), "a file the web server does not run names no engine")
	assert.Regexp(t, `define\( 'DB_PASSWORD', '[^']+' \);`, config.body)
	// Every key and every salt of the blog is a base64 text of thirty-two characters.
	assert.Len(t, blogSalt.FindAllString(config.body, -1), 8)
	assert.NotContains(t, config.body, "{{")
	kept := config.realWay(`wp-content/uploads/backups$`)
	named := blogDump.FindStringSubmatch(config.body)
	require.NotEmpty(t, kept, "the settings name the directory the dumps are kept in")
	require.Len(t, named, 2, "the settings name a dump of the database")
	assert.True(t, strings.HasSuffix(kept, strings.TrimSuffix(blogDumps, "/")), "the directory the job writes into is the directory the site serves")

	// 9. The dump of the database under the directory of uploads, as the file of settings
	// names it: a file of plain text, every visit another one.
	promised := func(backup step, target string) {
		t.Helper()
		require.Equal(t, http.StatusOK, backup.status, target)
		assert.Equal(t, "application/sql", backup.typeOf)
		assert.Equal(t, phpServer, backup.header.Get("Server"))
		assert.Empty(t, backup.header.Get("X-Powered-By"), "a file the web server gives as it stands names no engine")
		assert.GreaterOrEqual(t, len(backup.body), 16*1024)
		assert.NotContains(t, backup.body, "{{")
	}
	backup := c.get(trap, tokens.SQLDump, blogDumps+named[1])
	promised(backup, blogDumps+named[1])

	// The comment the job of backups writes names the directory the set is kept in: the walk
	// asks for it and goes on.
	way := backup.realWay(`^/wp-content/uploads/backups/$`)
	require.Equal(t, blogDumps, way, "the comment of the job names the directory of the set")
	again := c.get(trap, tokens.SQLDump, way)
	promised(again, way)

	c.check(map[string]map[string]uint64{
		trap: {
			"w1_login_fail": 1, "w3_login_form": 1, "w2_admin_redirect": 1, "w4_xmlrpc": 1, "w5_users": 1,
			"w6_sql_error": 1, "w7_dump": 1, "w9_config": 1, "w10_backup": 2,
			"w11_stylesheet": 1, "w12_logo": 1,
		},
	})
	c.depth(trap, 4)
}
