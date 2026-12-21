// SPDX-License-Identifier: MIT

// Package prompts holds the instructions for the neural network of the user, embedded in the
// binary: one file of Markdown per instruction at the root, and the parts they share — the
// rules every labyrinth is written by — under the directory of parts. The tarpit stores them
// and prints them; the network that follows one is the user's own, and none stands in the
// binary.
package prompts

import "embed"

// files are the instructions and their parts.
//
//go:embed *.md parts/*.md
var files embed.FS

// FS returns the instructions embedded, with their parts.
func FS() embed.FS { return files }
