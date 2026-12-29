// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// marker is the line a recipe of deploy/ carries before the output of routes stands in it.
const marker = "# succubus routes --scenarios scenarios --format "

// recipes are the recipes of the proxies of deploy/, by the name of the proxy routes prints.
var recipes = map[string]string{
	"nginx":   "nginx.conf.example",
	"caddy":   "Caddyfile.example",
	"traefik": "traefik.example.yml",
	"apache":  "apache.conf.example",
	"ingress": "ingress-nginx.example.yaml",
}

// TestRecipes_Deploy reads that what stands after the marker of each recipe of deploy/ is
// the output of routes on the samples of the release under the shipped configuration, byte
// for byte: a recipe is the example of the proxy with that output in place of the locations
// it ships.
func TestRecipes_Deploy(t *testing.T) {
	for format, name := range recipes {
		t.Run(format, func(t *testing.T) {
			onDisk, err := os.ReadFile(filepath.Join("..", "..", "deploy", name)) //nolint:gosec // the path is the test's own, in the repository
			require.NoError(t, err)
			_, after, found := strings.Cut(string(onDisk), marker+format+"\n")
			require.True(t, found, "the recipe carries the line of the marker")
			out, _, err := routed(t, "--format", format, "--scenarios", "../../scenarios", "--config", "../../configs/config.example.yaml")
			require.NoError(t, err)
			assert.Equal(t, out, after, "after the marker stands the output of the command, and nothing else")
		})
	}
}

// embedded matches the line a file of a set of the cluster is named by, as a block of text.
var embedded = regexp.MustCompile(`^  ([a-z0-9-]+\.yaml): \|$`)

// TestDeploy_ClusterSets reads that the sets the manifests and the chart of the cluster
// carry are the samples of the release: every sample, as it stands on disk, and no other
// file.
func TestDeploy_ClusterSets(t *testing.T) {
	const samples = "../../scenarios"
	names, err := os.ReadDir(samples)
	require.NoError(t, err)
	var want []string
	for _, name := range names {
		if filepath.Ext(name.Name()) == ".yaml" {
			want = append(want, name.Name())
		}
	}
	slices.Sort(want)
	require.NotEmpty(t, want, "the samples of the release")

	for _, path := range []string{"../../deploy/kubernetes/20-scenarios.yaml", "../../deploy/helm/values.yaml"} {
		t.Run(filepath.Base(path), func(t *testing.T) {
			text, err := os.ReadFile(path) //nolint:gosec // the path is the test's own, in the repository
			require.NoError(t, err)
			lines := strings.Split(string(text), "\n")

			var got []string
			for i := 0; i < len(lines); i++ {
				named := embedded.FindStringSubmatch(lines[i])
				if named == nil {
					continue
				}
				got = append(got, named[1])
				sample, err := os.ReadFile(filepath.Join(samples, named[1])) //nolint:gosec // the path is the test's own, in the repository
				require.NoError(t, err, "a file of the set is a sample of the release")
				var block []string
				for i++; i < len(lines) && (lines[i] == "" || strings.HasPrefix(lines[i], "    ")); i++ {
					block = append(block, strings.TrimPrefix(lines[i], "    "))
				}
				i--
				assert.Equal(t, strings.TrimSuffix(string(sample), "\n"), strings.Join(block, "\n"), "%s stands in the set as it stands on disk", named[1])
			}
			assert.Equal(t, want, got, "the set carries every sample of the release, and nothing else")
		})
	}
}
