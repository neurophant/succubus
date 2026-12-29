// SPDX-License-Identifier: MIT

package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/tokens"
)

// The ways on of the labyrinth of the API of records, each read by a rule tied to the shape of
// what carries it: a link of a record, taken by its relation in the document of JSON; a path
// in the note of an account; and the stamp of a part of the dump, with the number of the part,
// the count of the parts and the path the part is read by.
var (
	idorPath  = regexp.MustCompile(`/api/[A-Za-z0-9_./-]+`)
	idorStamp = regexp.MustCompile(`(?m)^-- \S+, part ([0-9]+) of ([0-9]+): GET (\S+)$`)
	idorPart  = regexp.MustCompile(`part=[0-9]+`)
)

func TestE2E_IDOR(t *testing.T) {
	walkIDOR(t)
}

func walkIDOR(t *testing.T) {
	c := newChain(t)
	const labyrinth = "idor-api"

	// 1. The records of the caller: a document of JSON as a serializer writes it, its counts as
	// numbers, and a record carries a link to itself.
	listing := c.get(labyrinth, tokens.JSON, "/api/orders")
	require.Equal(t, http.StatusOK, listing.status)
	assert.Equal(t, "application/json", listing.typeOf)
	idorCompact(t, listing.body)
	own := idorRead(t, listing.body)
	assert.IsType(t, float64(0), own["total"])
	assert.IsType(t, float64(0), own["page"])
	records, ok := own["data"].([]any)
	require.True(t, ok, "the listing carries its records")
	require.NotEmpty(t, records)
	var record string
	for _, each := range records {
		assert.IsType(t, float64(0), idorAt(each, "owner_id"))
		assert.IsType(t, float64(0), idorAt(each, "items"))
		if self, linked := idorAt(each, "_links", "self").(string); linked && record == "" {
			record = self
		}
	}
	require.NotEmpty(t, record, "a record of the listing links to itself")

	// 2. The record by its number: a document of JSON on one line, the number of the record of
	// the same type as in the listing, a record of someone else, and it links to the
	// collection it belongs to and to its customer.
	answer := c.get(labyrinth, tokens.JSON, record)
	require.Equal(t, http.StatusOK, answer.status)
	assert.Equal(t, "application/json", answer.typeOf)
	idorCompact(t, answer.body)
	other := idorRead(t, answer.body)
	assert.IsType(t, idorAt(records[0], "id"), other["id"], "the number of a record is of one type in the listing and in the record")
	assert.NotEqual(t, own["owner_id"], other["owner_id"], "the record by a number the caller did not list is the record of someone else")
	assert.Equal(t, "/api/orders", idorAt(other, "_links", "collection"))
	customer, linked := idorAt(other, "_links", "customer").(string)
	require.True(t, linked, "the record links to its customer")

	// 3. The collection of the accounts by the link of the customer: a listing of users, and a
	// note on one account names a path: the way on.
	accounts := c.get(labyrinth, tokens.UsersJSON, customer)
	require.Equal(t, http.StatusOK, accounts.status)
	assert.Equal(t, "application/json", accounts.typeOf)
	assert.GreaterOrEqual(t, len(accounts.body), 16*1024)
	users, ok := idorRead(t, accounts.body)["data"].([]any)
	require.True(t, ok, "the collection carries its accounts")
	way := ""
	for _, each := range users {
		if note, noted := each.(map[string]any)["note"].(string); noted && way == "" {
			way = idorPath.FindString(note)
		}
	}
	require.NotEmpty(t, way, "a note on an account names a path")

	// 4. The journal: a dump in parts. Each part is stamped with its number and the count of
	// the parts, and names the path it is read by; the walk asks for the part after it.
	for part := 1; part <= 2; part++ {
		dump := c.get(labyrinth, tokens.SQLDump, way)
		require.Equal(t, http.StatusOK, dump.status)
		assert.Equal(t, "application/sql", dump.typeOf)
		assert.Equal(t, fmt.Sprintf("attachment; filename=journal-part-%d.sql", part), dump.header.Get("Content-Disposition"))
		assert.GreaterOrEqual(t, len(dump.body), 16*1024)
		stamp := idorStamp.FindStringSubmatch(dump.body)
		require.NotNil(t, stamp, "part %d carries its stamp", part)
		assert.Equal(t, strconv.Itoa(part), stamp[1], "part %d is stamped with its number", part)
		count, err := strconv.Atoi(stamp[2])
		require.NoError(t, err)
		assert.Less(t, part, count, "part %d: the dump goes on past it", part)
		way = idorPart.ReplaceAllString(stamp[3], "part="+strconv.Itoa(part+1))
	}

	c.check(map[string]map[string]uint64{
		labyrinth: {"o0_list": 1, "o1_record": 1, "o2_accounts": 1, "o3_journal": 2},
	})
	c.depth(labyrinth, 3)
}

// idorRead reads the body of an answer as a document of JSON, as a client of the API does.
func idorRead(t *testing.T, body string) map[string]any {
	t.Helper()
	var document map[string]any
	require.NoError(t, json.Unmarshal([]byte(body), &document), "the body is a document of JSON")
	return document
}

// idorCompact holds a document of JSON written by hand to the way a serializer writes one: on
// one line, with nothing around its separators.
func idorCompact(t *testing.T, body string) {
	t.Helper()
	assert.NotContains(t, body, "\n", "the document stands on one line")
	assert.NotContains(t, body, ": ", "nothing stands after a colon")
	assert.NotContains(t, body, ", ", "nothing stands after a comma")
}

// idorAt returns the value a document of JSON keeps under a way of keys, each read in the
// document the key before names; nil where the way leads nowhere.
func idorAt(document any, way ...string) any {
	for _, key := range way {
		mapping, ok := document.(map[string]any)
		if !ok {
			return nil
		}
		document = mapping[key]
	}
	return document
}
