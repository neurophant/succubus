// SPDX-License-Identifier: MIT

// Package templates holds the skeletons of the labyrinths, embedded in the binary: one file
// per class of what an attacker looks for. A skeleton is a scenario whose names, paths and
// texts wait in slots for the command new to fill. Beside them stands the table of the
// classes: which skeletons imitate a weakness.
package templates

import "embed"

// files are the skeletons, one file of YAML per class, each embedded by its name: the table
// of the classes stands in the same directory and is none of them.
//
//go:embed actuator.yaml cms-sqli.yaml env-leak.yaml git-leak.yaml idor-api.yaml path-traversal.yaml rest-sqli.yaml ws-chat.yaml xss-search.yaml
var files embed.FS

// classes is the table of the classes, as its file carries it.
//
//go:embed cwe.yaml
var classes []byte

// FS returns the embedded skeletons.
func FS() embed.FS { return files }

// Classes returns the table of the classes, as embedded.
func Classes() []byte { return classes }
