// SPDX-License-Identifier: MIT

package cve

import (
	"encoding/json"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	records, unread, err := Load(os.DirFS(fixtureCopy))
	require.NoError(t, err)
	assert.Empty(t, unread)

	// Six records stand published: the rejected one and the file that is no record are left out.
	ids := make([]string, len(records))
	for i, record := range records {
		ids[i] = record.ID
		assert.NotEqual(t, "CVE-2999-1002", record.ID)
	}
	assert.ElementsMatch(t, []string{"CVE-2999-0001", "CVE-2999-0002", "CVE-2999-0003", "CVE-2999-1000", "CVE-2999-1001", "CVE-2999-12007"}, ids)
}

func TestLoad_Unread(t *testing.T) {
	// A copy in which some records do not read: the record that reads is returned, and each of
	// the others stands among the unread, in the order of the walk, with what kept it.
	files := fstest.MapFS{
		"cves/2999/0xxx/CVE-2999-0001.json": &fstest.MapFile{Data: fixtureRaw(t, "cves/2999/0xxx/CVE-2999-0001.json")},
		// The day of publication without the offset of its zone, as a record of the List carries it.
		"cves/2999/0xxx/CVE-2999-0002.json": &fstest.MapFile{Data: rewritten(t, "cves/2999/0xxx/CVE-2999-0002.json", "datePublished", "2999-03-10T00:00:00")},
		// A file named for a record that holds another.
		"cves/2999/1xxx/CVE-2999-1000.json": &fstest.MapFile{Data: fixtureRaw(t, "cves/2999/0xxx/CVE-2999-0003.json")},
		// A file of a record that holds no JSON.
		"cves/2999/1xxx/CVE-2999-1001.json": &fstest.MapFile{Data: []byte("{")},
	}
	records, unread, err := Load(files)
	require.NoError(t, err)
	assert.Len(t, records, 1)
	assert.Equal(t, "CVE-2999-0001", records[0].ID)

	require.Len(t, unread, 3)
	assert.Equal(t, "cves/2999/0xxx/CVE-2999-0002.json", unread[0].Place)
	assert.Contains(t, unread[0].String(), `CVE-2999-0002.json: CVE-2999-0002: the date "2999-03-10T00:00:00" is no timestamp of RFC 3339`)
	assert.Equal(t, "cves/2999/1xxx/CVE-2999-1000.json: the file is named for CVE-2999-1000 and holds the record CVE-2999-0003", unread[1].String())
	assert.Contains(t, unread[2].String(), "cves/2999/1xxx/CVE-2999-1001.json: not a record of the CVE List")
}

func TestLoad_Refused(t *testing.T) {
	// A tree with no record in it.
	_, _, err := Load(fstest.MapFS{"README.md": &fstest.MapFile{Data: []byte("nothing")}})
	require.Error(t, err)
	assert.ErrorContains(t, err, "no published record stands under the directory: a file of a record")

	// A tree in which no record reads: named by the first that could not be read.
	_, unread, err := Load(fstest.MapFS{"CVE-2999-0001.json": &fstest.MapFile{Data: []byte("{")}})
	require.Error(t, err)
	assert.ErrorContains(t, err, "no published record stands under the directory; the first that could not be read: CVE-2999-0001.json: not a record of the CVE List")
	assert.Empty(t, unread)
}

func TestFind(t *testing.T) {
	want := fixture(t, "cves/2999/0xxx/CVE-2999-0001.json")

	// Under the root of the copy, and under its directory of the records: the leaf of the year
	// names the number of the identifier without its last digits, four or five of them alike.
	for _, root := range []string{fixtureCopy, fixtureCopy + "/cves"} {
		record, err := Find(os.DirFS(root), "CVE-2999-0001")
		require.NoError(t, err, root)
		assert.Equal(t, want.ID, record.ID)
		record, err = Find(os.DirFS(root), "CVE-2999-12007")
		require.NoError(t, err, root)
		assert.Equal(t, "CVE-2999-12007", record.ID)
	}

	// A copy of another layout: the record is looked for through the tree.
	files := fstest.MapFS{"exports/anywhere/CVE-2999-0001.json": &fstest.MapFile{Data: fixtureRaw(t, "cves/2999/0xxx/CVE-2999-0001.json")}}
	record, err := Find(files, "CVE-2999-0001")
	require.NoError(t, err)
	assert.Equal(t, want.Description, record.Description)

	assert.Equal(t, "CVE-2999-0001", record.ID)
}

func TestFind_Refused(t *testing.T) {
	_, err := Find(os.DirFS(fixtureCopy), "2999-0001")
	require.Error(t, err)
	assert.ErrorContains(t, err, "no identifier of a record")

	_, err = Find(os.DirFS(fixtureCopy), "CVE-2999-31337")
	require.Error(t, err)
	assert.ErrorContains(t, err, "no record CVE-2999-31337 stands under the directory")

	_, err = Find(os.DirFS(fixtureCopy), "CVE-2999-1002")
	require.ErrorIs(t, err, ErrRejected)

	// The file of another name under the leaf of the record.
	files := fstest.MapFS{"cves/2999/0xxx/CVE-2999-0001.json": &fstest.MapFile{Data: []byte("{")}}
	_, err = Find(files, "CVE-2999-0001")
	require.Error(t, err)
}

// rewritten returns a record of the fixture copy with one field of its metadata set to
// another value.
func rewritten(t *testing.T, name, key string, value any) []byte {
	t.Helper()
	var record map[string]any
	require.NoError(t, json.Unmarshal(fixtureRaw(t, name), &record))
	record["cveMetadata"].(map[string]any)[key] = value
	data, err := json.Marshal(record)
	require.NoError(t, err)
	return data
}

// fixtureRaw returns the bytes of a record of the fixture copy.
func fixtureRaw(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(fixtureCopy + "/" + name) //nolint:gosec // the path is the test's own, under testdata
	require.NoError(t, err)
	return data
}
