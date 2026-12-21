// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// published returns a record of the CVE List as the command reads it: published, with a
// product and one weakness, and the day of publication it is given.
func published(id, day string) []byte {
	return []byte(fmt.Sprintf(`{"dataType":"CVE_RECORD","cveMetadata":{"cveId":%q,"state":"PUBLISHED",`+
		`"assignerShortName":"fixture","datePublished":%q},"containers":{"cna":{`+
		`"descriptions":[{"lang":"en","value":"A fixture of the tests of Succubus, in the shape of a record of the CVE List: not a real vulnerability."}],`+
		`"affected":[{"vendor":"Example","product":"ExampleDB"}],"problemTypes":[{"descriptions":[{"cweId":"CWE-89"}]}]}}}`,
		id, day))
}

// The fixture copy of the CVE List and the fixture of the catalog that the package cve reads.
var (
	fixtureCopy    = filepath.Join("..", "..", "internal", "cve", "testdata", "copy")
	fixtureCatalog = filepath.Join("..", "..", "internal", "cve", "testdata", "kev", "known.json")
)

// designation matches the line under the table: the designation and the license the CVE List
// asks a copy to carry, with the year of the day.
var designation = regexp.MustCompile(`^The CVE List: Copyright © 1999-(\d{4}), The MITRE Corporation\. ` +
	`Used under the CVE Program Terms of Use, https://www\.cve\.org/Legal/TermsOfUse$`)

// tableOf splits what cve prints into the lines of its table; the line under them carries the
// designation and the license of the CVE List with the year of the day.
func tableOf(t *testing.T, out string) []string {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	last := lines[len(lines)-1]
	year := designation.FindStringSubmatch(last)
	require.NotNil(t, year, last)
	assert.Equal(t, strconv.Itoa(time.Now().UTC().Year()), year[1])
	return lines[:len(lines)-1]
}

func TestCVE_Command(t *testing.T) {
	t.Run("with the catalog: every record, the first published last", func(t *testing.T) {
		out, err := executed(t, "cve", "--data", fixtureCopy, "--kev", fixtureCatalog)
		require.NoError(t, err)
		assert.Equal(t, []string{
			"CVE\t\tPUBLISHED\tPRODUCT\t\t\tCWE\t\t\tKEV\tSKELETON",
			"CVE-2999-1000\t2999-04-01\twidget (+1)\t\tCWE-506\t\t\t-\t-",
			"CVE-2999-12007\t2999-03-10\tRepository of Example\tCWE-200, CWE-639\t-\tgit-leak, env-leak, idor-api",
			"CVE-2999-0002\t2999-03-10\tFiles of Example\tCWE-22\t\t\tyes\tpath-traversal",
			"CVE-2999-0003\t2999-02-20\tPortal\t\t\tCWE-79\t\t\tyes\txss-search",
			"CVE-2999-0001\t2999-01-05\tExampleDB\t\tCWE-89\t\t\t-\trest-sqli, cms-sqli",
			"CVE-2999-1001\tnone is named\tLate\t\t\tCWE-89\t\t\t-\trest-sqli, cms-sqli",
		}, tableOf(t, out))
	})

	t.Run("the directory of the records, no catalog, a day and a limit", func(t *testing.T) {
		out, err := executed(t, "cve", "--data", filepath.Join(fixtureCopy, "cves"), "--since", "2999-03-10", "--limit", "2")
		require.NoError(t, err)
		assert.Equal(t, []string{
			"CVE\t\tPUBLISHED\tPRODUCT\t\t\tCWE\t\t\tSKELETON",
			"CVE-2999-1000\t2999-04-01\twidget (+1)\t\tCWE-506\t\t\t-",
			"CVE-2999-12007\t2999-03-10\tRepository of Example\tCWE-200, CWE-639\tgit-leak, env-leak, idor-api",
		}, tableOf(t, out))
	})

	t.Run("the flags keep what they name", func(t *testing.T) {
		out, err := executed(t, "cve", "--data", fixtureCopy, "--kev", fixtureCatalog, "--kev-only", "--product", "EXAMPLE")
		require.NoError(t, err)
		assert.Equal(t, []string{
			"CVE\t\tPUBLISHED\tPRODUCT\t\t\tCWE\tKEV\tSKELETON",
			"CVE-2999-0002\t2999-03-10\tFiles of Example\tCWE-22\tyes\tpath-traversal",
		}, tableOf(t, out))

		// A weakness in the lower case reads as the dictionary writes it.
		out, err = executed(t, "cve", "--data", fixtureCopy, "--cwe", "cwe-79")
		require.NoError(t, err)
		assert.Equal(t, []string{
			"CVE\t\tPUBLISHED\tPRODUCT\tCWE\tSKELETON",
			"CVE-2999-0003\t2999-02-20\tPortal\tCWE-79\txss-search",
		}, tableOf(t, out))
	})

	t.Run("nothing passes", func(t *testing.T) {
		out, err := executed(t, "cve", "--data", fixtureCopy, "--since", "2999-05-01")
		require.NoError(t, err)
		assert.Equal(t, []string{"CVE\tPUBLISHED\tPRODUCT\tCWE\tSKELETON"}, tableOf(t, out))
	})

	t.Run("a record that does not read stands in no selection and is counted", func(t *testing.T) {
		// A copy of two records, one of them with the day of publication written without the
		// offset of its zone, as a record of the List carries it.
		whole := t.TempDir()
		for name, data := range map[string][]byte{
			"CVE-2999-0001.json": published("CVE-2999-0001", "2999-01-05T10:00:00.000Z"),
			"CVE-2999-0002.json": published("CVE-2999-0002", "2999-03-10T00:00:00"),
		} {
			require.NoError(t, os.WriteFile(filepath.Join(whole, name), data, 0o600))
		}

		out, err := executed(t, "cve", "--data", whole)
		require.NoError(t, err)
		lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
		require.GreaterOrEqual(t, len(lines), 2)
		assert.Equal(t, `Records of the copy that could not be read, and stand in no selection: 1; the first: CVE-2999-0002.json: `+
			`CVE-2999-0002: the date "2999-03-10T00:00:00" is no timestamp of RFC 3339: parsing time "2999-03-10T00:00:00" as "2006-01-02T15:04:05Z07:00": cannot parse "" as "Z07:00"`,
			lines[len(lines)-2])
		assert.Equal(t, []string{
			"CVE\t\tPUBLISHED\tPRODUCT\t\tCWE\tSKELETON",
			"CVE-2999-0001\t2999-01-05\tExampleDB\tCWE-89\trest-sqli, cms-sqli",
		}, lines[:len(lines)-2])
	})

	t.Run("refused", func(t *testing.T) {
		for _, args := range [][]string{
			{"cve"},
			{"cve", "--data", fixtureCopy, "--kev-only"},
			{"cve", "--data", fixtureCopy, "--cwe", "89"},
			{"cve", "--data", fixtureCopy, "--since", "03/10/2999"},
			{"cve", "--data", filepath.Join(fixtureCopy, "nowhere")},
			{"cve", "--data", fixtureCatalog},
			{"cve", "--data", fixtureCopy, "--kev", filepath.Join(fixtureCopy, "nowhere.json")},
			{"cve", "--data", fixtureCopy, "--kev", fixtureCopy},
		} {
			_, err := executed(t, args...)
			require.Error(t, err, strings.Join(args, " "))
		}
	})
}

func TestPrompt_CVE(t *testing.T) {
	out, err := executed(t, "prompt", "cve", "--cve", "CVE-2999-0002", "--data", fixtureCopy)
	require.NoError(t, err)

	// The record stands in the instruction, every field in its place, and its links as a list.
	assert.Contains(t, out, "Its identifier: `CVE-2999-0002`")
	assert.Contains(t, out, "Published: 2999-03-10.")
	assert.Contains(t, out, "The product or the package it concerns: Files of Example.")
	assert.Contains(t, out, "The weakness, as the dictionary names it: CWE-22.")
	assert.Contains(t, out, "  - https://example.internal/adv/0002")

	// The skeleton of the class of the record stands in a fence, its slots unfilled.
	assert.Contains(t, out, "## The skeleton of the class\n\n```yaml\n# SPDX-License-Identifier: MIT\n")
	assert.Contains(t, out, "id: \"[[service]]-traversal\"")
	assert.Contains(t, out, "\n```\n")

	// The designation and the license the CVE List asks a copy to carry, with the year of the day.
	assert.Contains(t, out, "Copyright © 1999-"+strconv.Itoa(time.Now().UTC().Year())+", The MITRE Corporation")
	assert.Contains(t, out, "https://www.cve.org/Legal/TermsOfUse")

	// Without the name of the instruction, the record names it.
	unnamed, err := executed(t, "prompt", "--cve", "CVE-2999-0002", "--data", filepath.Join(fixtureCopy, "cves"))
	require.NoError(t, err)
	assert.Equal(t, out, unnamed)

	t.Run("a class of two skeletons: the first of the table stands, or the one named", func(t *testing.T) {
		out, err := executed(t, "prompt", "cve", "--cve", "CVE-2999-0001", "--data", fixtureCopy)
		require.NoError(t, err)
		assert.Contains(t, out, "id: \"[[entity]]-sqli\"")

		out, err = executed(t, "prompt", "cve", "--cve", "CVE-2999-0001", "--data", fixtureCopy, "--template", "cms-sqli")
		require.NoError(t, err)
		assert.Contains(t, out, "id: \"cms-[[code]]\"")
	})

	t.Run("a record whose weakness no skeleton imitates", func(t *testing.T) {
		out, err := executed(t, "prompt", "cve", "--cve", "CVE-2999-1000", "--data", fixtureCopy)
		require.NoError(t, err)
		assert.Contains(t, out, "The product or the package it concerns: widget, Widget Hub.")
		assert.Contains(t, out, "## The skeleton of the class\n\nNo skeleton of the binary imitates the weakness of this record.")
		assert.NotContains(t, out, "```yaml")
	})

	t.Run("a record that names no day and no link", func(t *testing.T) {
		out, err := executed(t, "prompt", "cve", "--cve", "CVE-2999-1001", "--data", fixtureCopy)
		require.NoError(t, err)
		assert.Contains(t, out, "Published: none is named.")
		assert.Contains(t, out, "  - none is named\n")
	})

	t.Run("refused", func(t *testing.T) {
		_, err := executed(t, "prompt", "cve", "--cve", "CVE-2999-0002")
		require.Error(t, err)
		assert.ErrorContains(t, err, "name its directory with --data")

		for _, args := range [][]string{
			{"prompt", "cve", "--cve", "2999-0002", "--data", fixtureCopy},
			{"prompt", "cve", "--cve", "CVE-2999-31337", "--data", fixtureCopy},
			{"prompt", "cve", "--cve", "CVE-2999-1002", "--data", fixtureCopy},
			{"prompt", "cve", "--cve", "CVE-2999-0002", "--data", fixtureCopy, "--template", "nope"},
			{"prompt", "cve", "--cve", "CVE-2999-0002", "--data", fixtureCatalog},
		} {
			_, err := executed(t, args...)
			require.Error(t, err, strings.Join(args, " "))
		}
	})
}
