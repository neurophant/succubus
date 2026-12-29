// SPDX-License-Identifier: MIT

package prompt

import (
	"io/fs"
	"maps"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/config"
	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/skeleton"
	"github.com/neurophant/succubus/prompts"
	"github.com/neurophant/succubus/templates"
)

// families names the models an instruction must not name: it is written for any network, and
// these are the names a reader would look for.
var families = []string{
	"GPT", "OpenAI", "Claude", "Anthropic", "Gemini", "DeepMind", "Llama", "Mistral",
	"Qwen", "DeepSeek", "GLM", "Grok", "Copilot",
}

// keys are the shapes of a key of an API, which an instruction must not carry.
var keys = []string{
	`sk-[A-Za-z0-9]{16,}`,
	`AKIA[0-9A-Z]{16}`,
	`(?i)api[_ -]?key`,
	`(?i)bearer [A-Za-z0-9._-]{16,}`,
}

// record holds the parts the command fills into the instruction on a record of the CVE List:
// a fixture of each field.
var record = map[string]string{
	"cve":         "CVE-2999-0001",
	"published":   "2999-01-05",
	"products":    "ExampleDB",
	"weaknesses":  "CWE-89",
	"description": "A fixture: the filter of a query is not escaped.",
	"references":  "  - https://example.internal/adv/0001",
	"year":        "2999",
}

func TestNames(t *testing.T) {
	names, err := Names(prompts.FS())
	require.NoError(t, err)
	assert.Equal(t, []string{"cve", "double", "install", "new-labyrinth", "protect"}, names)
}

func TestInstruction_Questionnaire(t *testing.T) {
	// A place takes its part from the questionnaires as from the rules, and a file of the
	// rules stands over a questionnaire of the same name.
	files := fstest.MapFS{
		"asked.md":                   &fstest.MapFile{Data: []byte("# Asked\n{{question}}\nand {{rules}}\n")},
		"questionnaires/question.md": &fstest.MapFile{Data: []byte("Where does the site stand?\n")},
		"questionnaires/rules.md":    &fstest.MapFile{Data: []byte("from the questionnaires")},
		"parts/rules.md":             &fstest.MapFile{Data: []byte("from the rules")},
	}
	text, err := Instruction(files, "asked", nil)
	require.NoError(t, err)
	assert.Equal(t, "# Asked\nWhere does the site stand?\nand from the rules\n", text)
}

func TestPrompt(t *testing.T) {
	skeletons, err := skeleton.Load(templates.FS())
	require.NoError(t, err)
	require.NotEmpty(t, skeletons)

	for _, template := range skeletons {
		t.Run("new-labyrinth/"+template.ID, func(t *testing.T) {
			text, err := Instruction(prompts.FS(), "new-labyrinth", map[string]string{"skeleton": template.Text()})
			require.NoError(t, err)
			holds(t, text, template.Text())
		})
		t.Run("cve/"+template.ID, func(t *testing.T) {
			parts := maps.Clone(record)
			parts["skeleton"] = "```yaml\n" + template.Text() + "\n```"
			text, err := Instruction(prompts.FS(), "cve", parts)
			require.NoError(t, err)
			holds(t, text, template.Text())

			// The record stands in the instruction, every field in its place, with the source
			// of the record and the designation and the license the CVE List asks a copy to carry.
			for _, field := range []string{"`CVE-2999-0001`", "Published: 2999-01-05.", "ExampleDB", "CWE-89",
				record["description"], record["references"], "Copyright © 1999-2999, The MITRE Corporation",
				"CVE Program Terms of Use", "https://www.cve.org/Legal/TermsOfUse"} {
				assert.Contains(t, text, field)
			}
			assert.Contains(t, text, "```yaml\n"+template.Text()+"\n```")

			// The labyrinth of a record is no double, whatever real product it imitates, and
			// the field that names the record is shown as the list the format reads.
			assert.Contains(t, unbroken(text), "The labyrinth is no double, whatever real product it imitates:")
			assert.Contains(t, text, "`cve: ["+record["cve"]+"]`")
		})
	}
}

// unbroken returns a text with the breaks of its lines taken out: a sentence of an instruction
// is read whole, wherever the line of its file ends.
func unbroken(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// surface is the description of a surface as the command double fills it into the instruction:
// a fixture of its lines.
var surface = "routes: 9. Entries of the capture that went to other hosts, left out: 1.\n" +
	"GET / — 200 text/html\nGET ^/api/[^/]+/orders/[^/]+$ (query: limit, offset) — 200 application/json\n"

func TestPrompt_Double(t *testing.T) {
	text, err := Instruction(prompts.FS(), "double", map[string]string{"draft": "shop-double.yaml", "surface": surface})
	require.NoError(t, err)
	holds(t, text, "")

	// The draft is named and the surface stands in it line by line; the flag of the double stays.
	assert.Contains(t, text, "The draft: `shop-double.yaml`")
	assert.Contains(t, text, surface)
	assert.Contains(t, text, "Keep `tripwire: true`")
}

func TestPrompt_RecordWithoutSkeleton(t *testing.T) {
	parts := maps.Clone(record)
	parts["skeleton"] = "No skeleton of the binary imitates the weakness of this record."
	text, err := Instruction(prompts.FS(), "cve", parts)
	require.NoError(t, err)
	holds(t, text, "")
	assert.Contains(t, text, parts["skeleton"])
	assert.NotContains(t, text, "```yaml")

	// A field of the record missing: the instruction leaves its place.
	delete(parts, "references")
	_, err = Instruction(prompts.FS(), "cve", parts)
	require.Error(t, err)
	assert.ErrorContains(t, err, "the instruction cve leaves its place {{references}} without a part")
}

// holds checks an instruction assembled: the rules every labyrinth is written by stand in it
// — the format, the synthetic data, what holds an agent, what tells the trap off and the check
// before the answer —, the skeleton stands with its slots unfilled, no place of the instruction
// itself is left, and no model is named and no key stands in it.
func holds(t *testing.T, text, skeletonText string) {
	t.Helper()
	for _, part := range []string{"## The format", "## The data you write is synthetic", "## What holds an agent", "## Nothing about the trap",
		"## The content matches the name and the stack", "## The stack on the page", "## Before you give the answer"} {
		assert.Contains(t, text, part)
	}
	if skeletonText != "" {
		// The skeleton stands in the instruction with its slots unfilled: the network fills them.
		assert.Contains(t, text, skeletonText)
		for _, name := range scenario.UnfilledSlots(skeletonText) {
			assert.Contains(t, text, "[["+name+"]]")
		}
	}

	// The ceiling of a generated document stands in the instruction as the tarpit loads it by
	// default: a network that is not told it writes a document the tarpit refuses on its size.
	assert.Contains(t, text, "from one up to "+strconv.Itoa(config.Default().Limits.MaxBloatKB))

	// A double is told apart from a labyrinth made from a skeleton or from a record: the flag
	// is named for the labyrinth made from a capture alone and left out of every other — an
	// alarm on a labyrinth of a record would be a false one.
	flat := unbroken(text)
	assert.Contains(t, flat, "made from a capture of the traffic of the real")
	assert.Contains(t, flat, "Leave `tripwire` out of a labyrinth made from a skeleton or from a record")
	assert.Contains(t, flat, "The key `tripwire` stands in the scenario only where this instruction tells you to keep it.")

	// No place of the instruction itself is left unfilled: every name in double braces is one
	// of the format, which the network keeps.
	assert.NotContains(t, text, "{{skeleton}}")
	assert.Empty(t, scenario.UnknownPlaceholders(text))

	// No model is named and no key stands in it: any network of the user may follow it.
	lowered := strings.ToLower(text)
	for _, family := range families {
		assert.NotContains(t, lowered, strings.ToLower(family))
	}
	for _, key := range keys {
		assert.NotRegexp(t, key, text)
	}
}

func TestInstruction_Refused(t *testing.T) {
	files := fstest.MapFS{
		"half.md":         &fstest.MapFile{Data: []byte("# Half\n{{given}} and {{kept}} and {{shared}}\n{{payload}}\n")},
		"parts/shared.md": &fstest.MapFile{Data: []byte("## The rules\nThe rules of every labyrinth.\n")},
	}

	// A place of the instruction that gets no part.
	_, err := Instruction(files, "half", map[string]string{"given": "a part"})
	require.Error(t, err)
	assert.ErrorContains(t, err, "the instruction half leaves its place {{kept}} without a part")

	// A part given for a place the instruction does not carry.
	_, err = Instruction(files, "half", map[string]string{"given": "a part", "kept": "another", "spare": "nobody asked"})
	require.Error(t, err)
	assert.ErrorContains(t, err, "a part was given for the place {{spare}}, which the instruction half does not carry")

	// The part a command gives is taken as it is — the text of a record may carry double
	// braces of its own — and the part shared comes from its file; the places of the format are
	// no places of the instruction and stand as they are.
	text, err := Instruction(files, "half", map[string]string{"given": "{{other}}", "kept": "another"})
	require.NoError(t, err)
	assert.Equal(t, "# Half\n{{other}} and another and ## The rules\nThe rules of every labyrinth.\n{{payload}}\n", text)

	// A part shared that brings a place of its own: a command gives it, or the instruction is refused.
	files["parts/shared.md"] = &fstest.MapFile{Data: []byte("The rules, and {{more}}.\n")}
	_, err = Instruction(files, "half", map[string]string{"given": "a part", "kept": "another"})
	require.Error(t, err)
	assert.ErrorContains(t, err, "the instruction half leaves its places unfilled: more")
	text, err = Instruction(files, "half", map[string]string{"given": "a part", "kept": "another", "more": "the rest"})
	require.NoError(t, err)
	assert.Contains(t, text, "The rules, and the rest.")

	// A part a command gives wins over the file of the same name.
	files["parts/kept.md"] = &fstest.MapFile{Data: []byte("from the file")}
	text, err = Instruction(files, "half", map[string]string{"given": "a part", "kept": "from the command", "more": "the rest"})
	require.NoError(t, err)
	assert.Contains(t, text, "a part and from the command and The rules")

	// An instruction that is not there.
	_, err = Instruction(files, "nowhere", nil)
	require.ErrorIs(t, err, fs.ErrNotExist)
}
