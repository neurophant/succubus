// SPDX-License-Identifier: MIT

package scenario

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTemplates(t *testing.T) {
	cases := []struct {
		name     string
		template string
		unknown  []string
	}{
		{"every placeholder named by the format", `{{payload}} {{request_id}} {{host}} {{remote_addr}} {{now_rfc3339}} {{now_unix}}`, nil},
		{"every fake value", `{{fake.ipv4}} {{fake.uuid}} {{fake.email}} {{fake.username}} {{fake.name}} {{fake.domain}} {{fake.password}} {{fake.md5}} {{fake.sha1}} {{fake.sha256}} {{fake.b64}} {{fake.jwt}} {{fake.iso8601}}`, nil},
		{"every name of a labyrinth", `{{site.ipv4}} {{site.uuid}} {{site.email}} {{site.username}} {{site.name}} {{site.domain}} {{site.password}} {{site.md5}} {{site.sha1}} {{site.sha256}} {{site.b64}} {{site.jwt}} {{site.iso8601}}`, nil},
		{"a suffix selects an independent value", `{{fake.uuid.2}} {{fake.name.12}} {{site.domain.2}}`, nil},
		{"text without placeholders", `{"total":3}`, nil},
		{"a typo is unknown", `{{fake.usernme}}`, []string{"fake.usernme"}},
		{"a value with a suffix can be unknown", `{{fake.typo.2}}`, []string{"fake.typo.2"}},
		{"a kind the generator does not draw is unknown under site too", `{{site.company}}`, []string{"site.company"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.unknown, UnknownPlaceholders(tc.template))
		})
	}
}

func TestLoad_TemplateErrorCarriesItsLine(t *testing.T) {
	const scenario = `id: templates
name: templates
routes:
  - when: { path: /a }
    goto: s0
states:
  s0:
    headers:
      X-Sign: "{{fake.md5}}"
    body: "ok {{fake.typo}}"
`
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "scenario.yaml"), []byte(scenario), 0o600))
	_, err := Load(dir, testLimits)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "scenario.yaml:10: E11: templates: state s0: unknown placeholder {{fake.typo}}")
}
