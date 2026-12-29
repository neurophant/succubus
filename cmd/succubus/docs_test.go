// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/neurophant/succubus/internal/config"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/require"
)

// The pages the guard reads: the README at the root and the pages of docs/.
const (
	readmePath = "../../README.md"
	docsPath   = "../../docs"
)

// TestDocs_NameFlags reads that every flag of every command of the binary is named in a page
// of the package: a flag the documentation never names is a flag the reader never meets.
func TestDocs_NameFlags(t *testing.T) {
	pages := pagesOf(t)
	var missing []string
	eachCommand(newRootCommand(), func(cmd *cobra.Command) {
		cmd.Flags().VisitAll(func(flag *pflag.Flag) {
			if flag.Name == "help" {
				return
			}
			if !namedInAny(pages, "--"+flag.Name) {
				missing = append(missing, cmd.CommandPath()+" --"+flag.Name)
			}
		})
	})
	require.Empty(t, missing, "flags no page of the package names")
}

// TestDocs_NameConfigKeys reads that every key of the configuration, by its path from the
// root of the file, stands on the page of the configuration.
func TestDocs_NameConfigKeys(t *testing.T) {
	page := readPage(t, filepath.Join(docsPath, "configuration.md"))
	var missing []string
	for _, key := range configKeys(reflect.TypeOf(config.Config{}), "") {
		if !strings.Contains(page, key) {
			missing = append(missing, key)
		}
	}
	require.Empty(t, missing, "keys of the configuration the page does not name")
}

// TestDocs_NameMetrics reads that every series the tarpit exposes is named on the page of
// monitoring or on the page of the architecture.
func TestDocs_NameMetrics(t *testing.T) {
	pages := []string{
		readPage(t, filepath.Join(docsPath, "monitoring.md")),
		readPage(t, filepath.Join(docsPath, "architecture.md")),
	}
	series := matchesOf(t, regexp.MustCompile(`"(succubus_[a-z_]+)"`), "../../internal/metrics", "../../internal/server")
	require.NotEmpty(t, series, "the packages of the metrics and of the server name their series")
	var missing []string
	for _, name := range series {
		if !namedInAny(pages, name) {
			missing = append(missing, name)
		}
	}
	require.Empty(t, missing, "series no page names")
}

// TestDocs_NameFormatKeys reads that every key of the scenario format is named on the page
// of the format.
func TestDocs_NameFormatKeys(t *testing.T) {
	page := readPage(t, filepath.Join(docsPath, "scenario-schema.md"))
	keys := matchesOf(t, regexp.MustCompile(`yaml:"([a-z_]+)[,"]`), "../../internal/scenario")
	require.NotEmpty(t, keys, "the package of the format names its keys")
	var missing []string
	for _, key := range keys {
		if !regexp.MustCompile(`\b` + regexp.QuoteMeta(key) + `\b`).MatchString(page) {
			missing = append(missing, key)
		}
	}
	require.Empty(t, missing, "keys of the format the page does not name")
}

// eachCommand visits the command and every command under it.
func eachCommand(cmd *cobra.Command, visit func(*cobra.Command)) {
	visit(cmd)
	for _, child := range cmd.Commands() {
		eachCommand(child, visit)
	}
}

// configKeys returns the paths of the leaves of a struct of the configuration: a field of a
// struct is a step of the path, and any other field is a key.
func configKeys(t reflect.Type, prefix string) []string {
	var keys []string
	for i := range t.NumField() {
		field := t.Field(i)
		name, _, _ := strings.Cut(field.Tag.Get("yaml"), ",")
		if name == "" || name == "-" {
			continue
		}
		path := name
		if prefix != "" {
			path = prefix + "." + name
		}
		if field.Type.Kind() == reflect.Struct && field.Type.Name() != "Duration" {
			keys = append(keys, configKeys(field.Type, path)...)
			continue
		}
		keys = append(keys, path)
	}
	return keys
}

// matchesOf returns the first group of every match of the pattern over the files of the
// packages that are not tests, each once.
func matchesOf(t *testing.T, pattern *regexp.Regexp, packages ...string) []string {
	t.Helper()
	var found []string
	for _, dir := range packages {
		files, err := filepath.Glob(filepath.Join(dir, "*.go")) //nolint:gosec // the path is the test's own, in the repository
		require.NoError(t, err)
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			source, err := os.ReadFile(file) //nolint:gosec // the path is the test's own, in the repository
			require.NoError(t, err)
			for _, groups := range pattern.FindAllStringSubmatch(string(source), -1) {
				found = append(found, groups[1])
			}
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}

// pagesOf returns the README and every page of docs/.
func pagesOf(t *testing.T) []string {
	t.Helper()
	pages := []string{readPage(t, readmePath)}
	files, err := filepath.Glob(filepath.Join(docsPath, "*.md")) //nolint:gosec // the path is the test's own, in the repository
	require.NoError(t, err)
	for _, file := range files {
		pages = append(pages, readPage(t, file))
	}
	return pages
}

// readPage returns the text of a page of the repository.
func readPage(t *testing.T, path string) string {
	t.Helper()
	page, err := os.ReadFile(path) //nolint:gosec // the path is the test's own, in the repository
	require.NoError(t, err)
	return string(page)
}

// namedInAny reads whether the text stands in one of the pages at least.
func namedInAny(pages []string, text string) bool {
	return slices.ContainsFunc(pages, func(page string) bool { return strings.Contains(page, text) })
}
