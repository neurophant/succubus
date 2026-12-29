// SPDX-License-Identifier: MIT

// Package prompt assembles the instructions for the neural network of the user: a text the
// binary embeds and what a command fills into its places.
package prompt

import (
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/neurophant/succubus/internal/scenario"
)

// The directories of the parts an instruction shares with the others, in the order a place
// takes its part: a file a part, named as the place it fills. Under parts stand the rules
// every labyrinth is written by; under questionnaires stand the ones the operator answers.
const (
	partsDir          = "parts"
	questionnairesDir = "questionnaires"
)

// frontMatter is the part that opens the file of a skill: the front matter of the skill, in
// YAML between two lines of three dashes.
const frontMatter = "skill-frontmatter"

// Names lists the instructions a file system carries — the embedded ones — by name, without
// the ending of their files.
func Names(files fs.FS) ([]string, error) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if name, found := strings.CutSuffix(entry.Name(), ".md"); found && !entry.IsDir() {
			names = append(names, name)
		}
	}
	return names, nil
}

// Instruction returns an instruction of a file system with its places filled. A place of an
// instruction is a name in double braces that the format of a scenario does not name. A place
// takes the file of the shared parts that is named as it is — the rules every labyrinth is
// written by, or a questionnaire — or the part a command gives. The names of the format stand
// as they are: the network writes them into the labyrinth. An instruction that leaves its
// place without a part is refused, and so is a part given for a place the instruction does not
// carry. The part a command gives is taken as it is: the text of a record may carry double
// braces of its own.
func Instruction(files fs.FS, name string, parts map[string]string) (string, error) {
	data, err := fs.ReadFile(files, name+".md")
	if err != nil {
		return "", fmt.Errorf("the instruction %s: %w", name, err)
	}
	text := string(data)
	for _, place := range slices.Sorted(maps.Keys(places(text))) {
		if _, given := parts[place]; given {
			continue
		}
		shared, err := shared(files, place)
		if err != nil {
			return "", fmt.Errorf("the instruction %s leaves its place {{%s}} without a part", name, place)
		}
		text = strings.ReplaceAll(text, "{{"+place+"}}", shared)
	}
	standing := places(text)
	for _, place := range slices.Sorted(maps.Keys(standing)) {
		if _, given := parts[place]; !given {
			return "", fmt.Errorf("the instruction %s leaves its places unfilled: %s", name, place)
		}
	}
	for _, place := range slices.Sorted(maps.Keys(parts)) {
		if !standing[place] {
			return "", fmt.Errorf("a part was given for the place {{%s}}, which the instruction %s does not carry", place, name)
		}
		text = strings.ReplaceAll(text, "{{"+place+"}}", parts[place])
	}
	return text, nil
}

// Skill returns the file of a skill of an instruction: the front matter of the skill, a line
// of break, and the instruction with its places filled — what a command prints into the file
// of the skill, byte for byte.
func Skill(files fs.FS, name string, parts map[string]string) (string, error) {
	front, err := fs.ReadFile(files, path.Join(partsDir, frontMatter+".md"))
	if err != nil {
		return "", fmt.Errorf("the front matter of the skill: %w", err)
	}
	text, err := Instruction(files, name, parts)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(front), "\n") + "\n\n" + text, nil
}

// shared is the part a place takes from the file system: the file named as the place, under a
// directory of the shared parts, its breaks of line at the end cut.
func shared(files fs.FS, place string) (string, error) {
	for _, dir := range []string{partsDir, questionnairesDir} {
		data, err := fs.ReadFile(files, path.Join(dir, place+".md"))
		if err == nil {
			return strings.TrimRight(string(data), "\n"), nil
		}
	}
	return "", fs.ErrNotExist
}

// places returns the places an instruction carries unfilled: the names in double braces that
// the format of a scenario does not name.
func places(text string) map[string]bool {
	found := map[string]bool{}
	for _, name := range scenario.UnknownPlaceholders(text) {
		found[name] = true
	}
	return found
}
