// SPDX-License-Identifier: MIT

package prompt

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/config"
	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/prompts"
)

// repository is the root of the repository, where the sources of the instructions stand beside
// the file of the skill.
const repository = "../.."

// TestProtect reads the single source of the instruction of protection: the binary embeds the
// files of the repository as they stand, the instruction fills every place from the sources
// alone and prints the same twice, the skill of the repository is the front matter, a line of
// break and the instruction, and the instructions of the binary name protect and install.
func TestProtect(t *testing.T) {
	files := prompts.FS()
	names, err := Names(files)
	require.NoError(t, err)
	assert.Contains(t, names, "protect")
	assert.Contains(t, names, "install")

	// The sources of the repository are what the binary carries.
	for _, name := range []string{"protect.md", "install.md", path.Join(partsDir, frontMatter+".md")} {
		embedded, err := fs.ReadFile(files, name)
		require.NoError(t, err)
		onDisk, err := os.ReadFile(filepath.Join(repository, "prompts", filepath.FromSlash(name))) //nolint:gosec // the path is the test's own, in the repository
		require.NoError(t, err)
		assert.Equal(t, onDisk, embedded, name)
	}

	// The instruction fills every place from the sources alone, and prints the same twice.
	printed, err := Instruction(files, "protect", map[string]string{})
	require.NoError(t, err)
	again, err := Instruction(files, "protect", map[string]string{})
	require.NoError(t, err)
	assert.Equal(t, printed, again)
	assert.Empty(t, scenario.UnknownPlaceholders(printed), "no place of the instruction is left")

	// The rules of every source stand in it: the four every labyrinth is written by, and the two of the sources of code and of logs.
	for _, rule := range []string{"## The labyrinth from the swagger or the sources of the service", "## The labyrinth from the logs of the service"} {
		assert.Contains(t, printed, rule)
	}

	// Every section of the instruction stands in it, in its order.
	sections := []string{
		"## 1. Your role and the loop", "## 2. The questionnaires", "## 3. The sources of generation",
		"## 4. The configuration", "## 5. The proxy", "## 6. The monitoring", "## 7. The check",
		"## 8. What you must never do",
	}
	at := 0
	for _, section := range sections {
		at = strings.Index(printed[at:], section)
		require.NotEqual(t, -1, at, section)
	}

	// The skill of the repository is the front matter, a line of break and the instruction.
	skill, err := Skill(files, "protect", map[string]string{})
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(skill, "---\nname: succubus-operator\n"), skill[:len("---\nname: succubus-operator\n")])
	assert.True(t, strings.HasSuffix(skill, "\n---\n\n"+printed), "the front matter, a line of break and the instruction")
	onDisk, err := os.ReadFile(filepath.Join(repository, "skills", "succubus-operator", "SKILL.md")) //nolint:gosec // the path is the test's own, in the repository
	require.NoError(t, err)
	assert.Equal(t, skill, string(onDisk), "the skill of the repository is the print of the command")

	// The instruction of installation carries every place filled.
	_, err = Instruction(files, "install", map[string]string{})
	assert.NoError(t, err)
}

// questionnaires are the six the instruction carries, by the name of their files.
var questionnaires = []string{"deployment", "journal", "monitoring", "realism", "service", "source"}

// TestQuestionnaires reads the questionnaires: the binary embeds each as the repository
// carries it, every question of each ends with the choice of an answer of the operator's own,
// and the instruction carries every questionnaire in its section of the questionnaires.
func TestQuestionnaires(t *testing.T) {
	files := prompts.FS()
	entries, err := fs.ReadDir(files, questionnairesDir)
	require.NoError(t, err)
	var carried []string
	for _, entry := range entries {
		name := strings.TrimSuffix(entry.Name(), ".md")
		carried = append(carried, name)
		embedded, err := fs.ReadFile(files, path.Join(questionnairesDir, entry.Name()))
		require.NoError(t, err)
		onDisk, err := os.ReadFile(filepath.Join(repository, "prompts", questionnairesDir, entry.Name())) //nolint:gosec // the path is the test's own, in the repository
		require.NoError(t, err)
		assert.Equal(t, onDisk, embedded, entry.Name())

		for question, text := range questionsOf(string(embedded)) {
			assert.Regexp(t, `(?m)^   - a\) `, text, "the question %s carries options", question)
			last := strings.Split(strings.TrimRight(text, "\n"), "\n")
			assert.Regexp(t, `^   - [a-z]\) Your own answer[.:]`, last[len(last)-1],
				"the question %s ends with an answer of the operator's own", question)
		}
	}
	assert.ElementsMatch(t, questionnaires, carried)

	printed, err := Instruction(files, "protect", map[string]string{})
	require.NoError(t, err)
	for _, name := range questionnaires {
		text, err := fs.ReadFile(files, path.Join(questionnairesDir, name+".md"))
		require.NoError(t, err)
		assert.Contains(t, printed, strings.TrimRight(string(text), "\n"), name)
	}
}

// questionsOf splits a questionnaire into its questions by the lines that number them, each
// with the text that stands under its number.
func questionsOf(text string) map[string]string {
	questions := map[string]string{}
	number := ""
	for line := range strings.Lines(text) {
		if len(line) > 3 && line[0] >= '1' && line[0] <= '9' && line[1] == '.' && line[2] == ' ' {
			number = strings.TrimSpace(strings.TrimSuffix(line, "\n"))
			questions[number] = ""
			continue
		}
		if number != "" {
			questions[number] += line
		}
	}
	return questions
}

// filled are the keys of the configuration the answers of the questionnaires fill — each
// questionnaire names its own.
var filled = []string{
	"listen", "management.listen", "trusted_proxies", "exclude.user_agents", "exclude.cidrs", "exclude.paths",
	"domains", "robots", "serve_robots", "not_found_page", "raw_reflection", "delay_scale", "limits.max_hold",
	"log.requests_file",
}

// TestConfigurationKeys reads that every key of the configuration the instruction names — the
// keys of the table of its section of the configuration — is a key the configuration holds,
// for validate refuses a file that states a key it does not hold, and that every answer of
// the questionnaires has its key there.
func TestConfigurationKeys(t *testing.T) {
	printed, err := Instruction(prompts.FS(), "protect", map[string]string{})
	require.NoError(t, err)
	const head = "| The answer | The keys of `config.yaml` | The default |\n|---|---|---|\n"
	table := strings.Index(printed, head)
	require.NotEqual(t, -1, table, "the table of the answers against the keys stands in the instruction")

	known := map[string]bool{}
	for _, key := range keysOf(reflect.TypeOf(config.Config{}), "") {
		known[key] = true
	}
	named := map[string]bool{}
	for _, row := range regexp.MustCompile(`(?m)^\| [^|]+ \| ([^|]+) \|`).FindAllStringSubmatch(printed[table+len(head):], -1) {
		for _, key := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(row[1], -1) {
			named[key[1]] = true
			assert.True(t, known[key[1]], "the key %s of config.yaml is one the configuration holds", key[1])
		}
	}
	for _, key := range filled {
		assert.True(t, named[key], "the answer that fills %s stands in the table", key)
	}
}

// keysOf returns every key of a configuration as its file writes it: a field a path, the
// fields of a struct joined to theirs by a dot; a type that reads itself is one key.
func keysOf(t reflect.Type, prefix string) []string {
	var keys []string
	for i := range t.NumField() {
		field := t.Field(i)
		if field.Type.Kind() == reflect.Struct && field.Type.Name() != "Duration" {
			keys = append(keys, keysOf(field.Type, prefix+field.Tag.Get("yaml")+".")...)
			continue
		}
		keys = append(keys, prefix+field.Tag.Get("yaml"))
	}
	return keys
}
