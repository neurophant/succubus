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

// partsDir is the directory of the parts the instructions share: a file a part, named as the
// place it fills.
const partsDir = "parts"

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
// takes the file of the parts that is named as it is — the rules every labyrinth is written
// by — or the part a command gives. The names of the format stand as they are: the network
// writes them into the labyrinth. An instruction that leaves its place without a part is
// refused, and so is a part given for a place the instruction does not carry. The part a
// command gives is taken as it is: the text of a record may carry double braces of its own.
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
		shared, err := fs.ReadFile(files, path.Join(partsDir, place+".md"))
		if err != nil {
			return "", fmt.Errorf("the instruction %s leaves its place {{%s}} without a part", name, place)
		}
		text = strings.ReplaceAll(text, "{{"+place+"}}", strings.TrimRight(string(shared), "\n"))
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

// places returns the places an instruction carries unfilled: the names in double braces that
// the format of a scenario does not name.
func places(text string) map[string]bool {
	found := map[string]bool{}
	for _, name := range scenario.UnknownPlaceholders(text) {
		found[name] = true
	}
	return found
}
