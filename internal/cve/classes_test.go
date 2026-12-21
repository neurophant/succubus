// SPDX-License-Identifier: MIT

package cve

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/skeleton"
	"github.com/neurophant/succubus/templates"
)

func TestClasses(t *testing.T) {
	classes, err := ParseClasses([]byte("CWE-89: [rest-sqli, cms-sqli]\nCWE-200: [git-leak, env-leak]\nCWE-639: [idor-api]\n"))
	require.NoError(t, err)

	assert.Equal(t, []string{"rest-sqli", "cms-sqli"}, classes.OfEach([]string{"CWE-89"}))
	// In the order of the weaknesses, each skeleton named once.
	assert.Equal(t, []string{"git-leak", "env-leak", "idor-api"}, classes.OfEach([]string{"CWE-200", "CWE-639", "CWE-200"}))
	assert.Nil(t, classes.OfEach([]string{"CWE-506"}))
	assert.Nil(t, classes.OfEach(nil))

	weakness, lead := classes.Lead([]string{"CWE-506", "CWE-200", "CWE-89"})
	assert.Equal(t, "CWE-200", weakness)
	assert.Equal(t, []string{"git-leak", "env-leak"}, lead)
	weakness, lead = classes.Lead([]string{"CWE-506"})
	assert.Empty(t, weakness)
	assert.Nil(t, lead)

	assert.Equal(t, []string{"cms-sqli", "env-leak", "git-leak", "idor-api", "rest-sqli"}, classes.Named())
	assert.Equal(t, []string{"CWE-200", "CWE-639", "CWE-89"}, classes.Weaknesses())

	// The table returns copies: a change of what was given to a caller changes nothing.
	named := classes.OfEach([]string{"CWE-89"})
	named[0] = "changed"
	assert.Equal(t, "rest-sqli", classes.OfEach([]string{"CWE-89"})[0])
}

func TestParseClasses_Refused(t *testing.T) {
	for name, table := range map[string]string{
		"no YAML":                     "CWE-89: [rest-sqli\n",
		"a weakness of another shape": "89: [rest-sqli]\n",
		"no skeleton":                 "CWE-89: []\n",
		"a skeleton of another shape": "CWE-89: [Rest_SQL]\n",
		"a skeleton named twice":      "CWE-89: [rest-sqli, rest-sqli]\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ParseClasses([]byte(table))
			require.Error(t, err)
		})
	}
}

// The table the binary carries names the seven weaknesses of the plan, and every skeleton it
// names stands among the skeletons embedded and carries that weakness in its block.
func TestClasses_Embedded(t *testing.T) {
	classes, err := ParseClasses(templates.Classes())
	require.NoError(t, err)

	assert.Equal(t, []string{"CWE-1188", "CWE-200", "CWE-22", "CWE-538", "CWE-639", "CWE-79", "CWE-89"}, classes.Weaknesses())
	assert.Equal(t, []string{"actuator", "cms-sqli", "env-leak", "git-leak", "idor-api", "path-traversal", "rest-sqli", "xss-search"}, classes.Named())

	skeletons, err := skeleton.Load(templates.FS())
	require.NoError(t, err)
	for _, weakness := range classes.Weaknesses() {
		for _, named := range classes.OfEach([]string{weakness}) {
			template := skeleton.Find(skeletons, named)
			require.NotNil(t, template, "the table names %s for %s and no skeleton of the binary is named so", named, weakness)
			assert.True(t, slices.Contains(template.CWE, weakness), "the skeleton %s does not carry %s in its block", named, weakness)
		}
	}

	// The table stands beside the skeletons and is none of them.
	assert.Len(t, skeletons, 9)
}
